package tests

import (
	"bytes"
	"context"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/integration/builtin"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service/accountaccess"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service/module"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	coreaccess "github.com/futrx-com/remote.futrx.com/internal/core/access"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/integration/cline"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service/adapter"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service/auth"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/transport"
)

// TestClineGateway runs the pinned CLI against an isolated two-key gateway.
func TestClineGateway(t *testing.T) {
	users := assignmentUsers{"iris@example.test": 1}
	o, err := auth.OpenOwnership(t.TempDir(), users, users, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx := coreaccess.ContextWithActor(t.Context(), coreaccess.UserActor("iris@example.test"))
	root := t.TempDir()
	catalog, err := builtin.NewCatalogFor(service.HostEnvironment{Home: root, Environ: os.Environ, BaseURL: "https://gateway.invalid"})
	if err != nil {
		t.Fatal(err)
	}
	runtime, err := catalog.Build(module.BuildDependencies{AccountAuthorizer: o, Accounts: auth.NewAccountVault(o, o), APIKeys: o})
	if err != nil {
		t.Fatal(err)
	}
	id, err := accountaccess.New(o, runtime.Bindings()).Resolve(ctx, service.ProviderCline, "")
	if err != nil {
		t.Fatal(err)
	}
	if id == "" {
		t.Fatal("missing gateway")
	}
	pool := auth.NewNvidiaPool(o)
	pool.Discover = transport.GatewayDiscovery(odooTestTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"data":[{"id":"vendor/model-a"}]}`))}, nil
	}))
	for _, name := range []string{"first", "second"} {
		_, err = pool.Edit(ctx, coreaccess.Caller{IsAdmin: true}, auth.NvidiaEdit{Action: "add", Label: name, Key: "test-key-123456789-" + name})
		if err != nil {
			t.Fatal(err)
		}
	}
	provider := runtime.Lookup(service.ProviderCline)
	caps, err := provider.Capabilities(ctx, service.CapabilityRequest{})
	if err != nil {
		t.Fatal(err)
	}
	models := caps.Models
	if len(models) != 1 {
		t.Fatal(models)
	}
	var calls atomic.Int32
	mux := http.NewServeMux()
	routes := transport.NvidiaRoutes{Pool: pool, Transport: odooTestTransport(func(r *http.Request) (*http.Response, error) {
		body, _ := io.ReadAll(r.Body)
		if !bytes.Contains(body, []byte("vendor/model-a")) {
			t.Error("wrong upstream model")
		}
		n := calls.Add(1)
		if !bytes.Contains(body, []byte("Reply OK")) || (n == 3 && !bytes.Contains(body, []byte("prior turn"))) {
			t.Error("missing user input or history")
		}
		if n == 1 {
			if !strings.HasSuffix(r.Header.Get("Authorization"), "first") {
				t.Error("wrong first key")
			}
			return &http.Response{StatusCode: 429, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("quota exceeded"))}, nil
		}
		if !strings.HasSuffix(r.Header.Get("Authorization"), "second") {
			t.Error("wrong replacement key")
		}
		return &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"text/event-stream"}}, Body: io.NopCloser(strings.NewReader(`data: {"id":"mock","object":"chat.completion.chunk","created":1760000000,"model":"vendor/model-a","choices":[{"index":0,"delta":{"role":"assistant","content":"OK"},"finish_reason":null}]}

data: {"id":"mock","object":"chat.completion.chunk","created":1760000000,"model":"vendor/model-a","choices":[{"index":0,"delta":{},"finish_reason":"stop"}]}

data: [DONE]

`))}, nil
	})}
	routes.RegisterRoutes(mux)
	server := httptest.NewServer(mux)
	defer server.Close()
	home := t.TempDir()
	a := cline.Adapter{BaseURL: "https://gateway.invalid"}
	prompt := "Reply OK"
	for turn := 0; turn < 2; turn++ {
		runCtx, _, end, err := o.BeginUse(ctx, service.ProviderCline, id)
		if err != nil {
			t.Fatal(err)
		}
		defer end()
		model := models[0].ID
		run := adapter.Run{ModelProvider: "nvidia-team", Request: service.RunRequest{Model: model, Prompt: prompt}}
		dir := t.TempDir()
		grant := o.NvidiaGrant(runCtx, model)
		spec, err := a.Launch(run, adapter.LaunchContext{TempDir: dir, Home: filepath.Join(home, ".cline"), NvidiaGrant: grant})
		if err != nil {
			t.Fatal(err)
		}
		if err = spec.Validate(a.Manifest(), run); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.Join(spec.Args, " "), grant) {
			t.Fatal("grant in args")
		}
		if _, err = exec.LookPath("cline"); err != nil {
			t.Skip("Cline CLI not installed")
		}
		for _, file := range spec.TempFiles {
			data := bytes.ReplaceAll(file.Content, []byte(a.BaseURL), []byte(server.URL))
			if err = os.WriteFile(filepath.Join(dir, file.Name), data, 0600); err != nil {
				t.Fatal(err)
			}
		}
		proto := a.NewProtocol(run)
		out, err := proto.Start()
		if err != nil {
			t.Fatal(err)
		}
		timed, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		cmd := exec.CommandContext(timed, spec.Program, spec.Args...)
		cmd.Stdin = bytes.NewReader(bytes.Join(out.Writes, nil))
		cmd.Dir = home
		cmd.Env = []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
		raw, err := cmd.Output()
		if err != nil {
			t.Fatalf("CLI failed %v: %.400s", err, err.(*exec.ExitError).Stderr)
		}
		text := ""
		done := false
		for _, line := range bytes.Split(bytes.TrimSpace(raw), []byte("\n")) {
			output, err := proto.Decode(line)
			if err != nil {
				t.Fatal(err)
			}
			for _, e := range output.Events {
				switch e.Kind {
				case adapter.EventContent:
					text += e.Content.Text

				case adapter.EventTurnCompleted:
					done = true
				}
			}
		}
		if !done || text != "OK" || calls.Load() != int32(turn+2) {
			t.Fatalf("turn %d done %v text %q calls %d", turn, done, text, calls.Load())
		}
		prompt = "Previous history: prior turn. Reply OK"
		end()
		if pool.GrantActive(grant) {
			t.Fatal("grant not revoked")
		}
	}
}
