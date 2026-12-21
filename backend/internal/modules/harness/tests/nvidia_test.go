package tests

import (
	coreaccess "github.com/futrx-com/remote.futrx.com/internal/core/access"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service/auth"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/transport"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type odooTestTransport func(*http.Request) (*http.Response, error)

func (f odooTestTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestNvidiaPool(t *testing.T) {
	ctx := coreaccess.ContextWithActor(t.Context(), coreaccess.UserActor("iris@example.test"))
	dir := t.TempDir()
	if err := auth.OpenCredentials(dir).SaveHarnessAccounts(ctx, service.ProviderCodex, authTwoAccounts()); err != nil {
		t.Fatal(err)
	}
	owners, _, _ := assignmentFixture(t, dir, assignmentUsers{"iris@example.test": 1})
	state, err := owners.Assignments(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = owners.Assign(ctx, "iris@example.test", state.Revision, []string{"codex:work"}); err != nil {
		t.Fatal(err)
	}
	run, _, end, err := owners.BeginUse(ctx, service.ProviderCodex, "work")
	if err != nil {
		t.Fatal(err)
	}
	defer end()
	grant := owners.NvidiaGrant(run)
	pool := auth.NewNvidiaPool(owners)
	if _, err := pool.Edit(ctx, coreaccess.Caller{}, auth.NvidiaEdit{Action: "list"}); err == nil {
		t.Fatal("member management allowed")
	}
	admin := coreaccess.Caller{IsAdmin: true}
	var rows []auth.NvidiaKey
	for _, name := range []string{"first", "second"} {
		rows, err = pool.Edit(ctx, admin, auth.NvidiaEdit{Action: "add", Label: name, Key: "test-key-123456789-" + name})
		if err != nil {
			t.Fatal(err)
		}
	}
	if len(rows) != 2 {
		t.Fatal("missing keys")
	}
	mux := http.NewServeMux()
	calls := 0
	status := 503
	routes := transport.NvidiaRoutes{Pool: pool, Transport: odooTestTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Header.Get("X-Remote-Grant") != "" || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "Bearer test-key-123456789-"+rows[calls-1].Label {
			t.Fatal("unexpected outbound headers")
		}
		code := status
		if calls > 1 {
			code = 200
		}
		return &http.Response{StatusCode: code, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("data: response"))}, nil
	})}
	routes.RegisterRoutes(mux)
	send := func(token string) int {
		calls = 0
		req := httptest.NewRequest("POST", "/inference/nvidia/v1/chat/completions", strings.NewReader(`{"model":"moonshotai/kimi-k3.1-pro"}`))
		req.Header.Set("X-Remote-Grant", token)
		req.Header.Set("Cookie", "private")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		return w.Code
	}
	if send("") != 403 || calls != 0 {
		t.Fatal("missing grant allowed")
	}
	if send(grant) != 200 || calls != 2 {
		t.Fatal("ordered failover failed")
	}
	status = 429
	if send(grant) != 429 || calls != 1 {
		t.Fatal("rate-limited request retried")
	}
	end()
	if send(grant) != 403 || calls != 0 {
		t.Fatal("expired grant allowed")
	}
}
