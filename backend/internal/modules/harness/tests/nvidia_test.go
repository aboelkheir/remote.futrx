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
	pool.Discover = transport.GatewayDiscovery(odooTestTransport(func(r *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"data":[{"id":"moonshotai/kimi-k3.1-pro"}]}`))}, nil
	}))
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
	offset := 0
	fallback := false
	routes := transport.NvidiaRoutes{Pool: pool, Transport: odooTestTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.Header.Get("X-Remote-Grant") != "" || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "Bearer test-key-123456789-"+rows[(offset+calls-1)%len(rows)].Label {
			t.Fatal("unexpected outbound headers")
		}
		code := status
		if fallback {
			body, _ := io.ReadAll(r.Body)
			if calls <= 2 && !strings.Contains(string(body), "moonshotai/kimi-k3.1-pro") {
				t.Fatal("primary model changed before retrying the next key")
			}
		} else if calls+offset > 1 {
			code = 200
		}
		return &http.Response{StatusCode: code, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("data: response"))}, nil
	})}
	routes.RegisterRoutes(mux)
	interactive := false
	send := func(token string) int {
		calls = 0
		req := httptest.NewRequest("POST", "/inference/nvidia/v1/chat/completions", strings.NewReader(`{"model":"kimi-k3.1-pro"}`))
		req.Header.Set("X-Remote-Grant", token)
		req.Header.Set("Cookie", "private")
		if interactive {
			req.Header.Set("X-Remote-Client", "opencode")
		}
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
	interactive = true
	fallback = true
	if send(grant) != 400 || calls != 2 {
		t.Fatal("unexpected model fallback")
	}
	fallback = false
	interactive = false
	status = 429
	if send(grant) != 200 || calls != 2 {
		t.Fatal("quota did not switch keys")
	}
	offset = 1
	if send(grant) != 200 || calls != 1 {
		t.Fatal("limited key was reused")
	}
	if _, err := pool.Edit(ctx, admin, auth.NvidiaEdit{Action: "disable", ID: rows[1].ID}); err != nil {
		t.Fatal(err)
	}
	if send(grant) != 429 || calls != 0 {
		t.Fatal("cooldown or disabled key ignored")
	}
	interactive = true
	if send(grant) != 400 || calls != 0 {
		t.Fatal("OpenCode would retry exhausted pool")
	}
	end()
	if send(grant) != 403 || calls != 0 {
		t.Fatal("expired grant allowed")
	}
}

func TestNvidiaTeamSharedByDefault(t *testing.T) {
	users := assignmentUsers{"iris@example.test": 1, "bob@example.test": 2}
	owners, err := auth.OpenOwnership(t.TempDir(), users, users, nil)
	if err != nil {
		t.Fatal(err)
	}
	cfg := authNewAccountFakes(auth.AccountSet{}, authTestCredential("a", "token")).config()
	cfg.Provider = service.ProviderOpenCode
	_, err = auth.NewAccountVault(owners, owners).Open(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	err = owners.SaveHarnessAccounts(t.Context(), cfg.Provider, auth.AccountSet{Accounts: []auth.AccountRecord{{ID: "team", Label: "Team", Credential: []byte(`{"nvidia-team":{"type":"api","key":"example"}}`)}}})
	if err != nil {
		t.Fatal(err)
	}
	scopes := map[string]bool{}
	for email := range users {
		ctx := coreaccess.ContextWithActor(t.Context(), coreaccess.UserActor(email))
		run, scope, end, err := owners.BeginUse(ctx, cfg.Provider, "team")
		if err != nil {
			t.Fatal(err)
		}
		defer end()
		if scope == "" || scopes[scope] || owners.NvidiaGrant(run) == "" {
			t.Fatal("missing grant or shared home")
		}
		scopes[scope] = true
	}
	guest := coreaccess.ContextWithActor(t.Context(), coreaccess.UserActor("guest@example.test"))
	if _, _, _, err = owners.BeginUse(guest, cfg.Provider, "team"); err == nil {
		t.Fatal("unknown member allowed")
	}
}

func TestGatewayCatalogAndIsolation(t *testing.T) {
	users := assignmentUsers{"iris@example.test": 1, "bob@example.test": 2}
	o, err := auth.OpenOwnership(t.TempDir(), users, users, nil)
	if err != nil {
		t.Fatal(err)
	}
	cfg := authNewAccountFakes(auth.AccountSet{}, authTestCredential("a", "token")).config()
	cfg.Provider = service.ProviderOpenCode
	if _, err = auth.NewAccountVault(o, o).Open(t.Context(), cfg); err != nil {
		t.Fatal(err)
	}
	if err = o.SaveHarnessAccounts(t.Context(), cfg.Provider, auth.AccountSet{Accounts: []auth.AccountRecord{{ID: "team", Label: "Team", Credential: []byte(`{"nvidia-team":{"type":"api","key":"team"}}`)}}}); err != nil {
		t.Fatal(err)
	}
	bob := coreaccess.Caller{Email: "bob@example.test"}
	iris := coreaccess.Caller{Email: "iris@example.test", IsAdmin: true}
	ctx := coreaccess.ContextWithActor(t.Context(), coreaccess.UserActor(bob.Email))
	other := coreaccess.ContextWithActor(t.Context(), coreaccess.UserActor(iris.Email))
	pool := auth.NewNvidiaPool(o)
	pool.Discover = transport.GatewayDiscovery(odooTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.URL.String() != "https://example.test/v1/models" || r.Header.Get("Authorization") == "" {
			t.Error("wrong discovery request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"data":[{"id":"vendor/chat"},{"id":"text-embedding-3-large"},{"id":"vendor/chat"}]}`))}, nil
	}))
	edit := auth.NvidiaEdit{Personal: true, Action: "add", Label: "API one", Key: "secret-test-123456", Provider: "Test", BaseURL: "https://example.test/v1"}
	rows, err := pool.Edit(ctx, bob, edit)
	if err != nil || len(rows) != 1 || rows[0].Count != 1 || rows[0].Multi != 1 {
		t.Fatal(rows, err)
	}
	raw, _ := o.HarnessAccounts(ctx, "odoo-nvidia-pool")
	if strings.Contains(string(raw.Accounts[0].Credential), edit.Key) {
		t.Fatal("unsealed key")
	}
	if len(o.GatewayModels(other)) != 0 {
		t.Fatal("admin inherited personal key")
	}
	edit.Personal = false
	edit.Key = "client-test-123456"
	if _, err = pool.Edit(other, iris, edit); err != nil {
		t.Fatal(err)
	}
	models := o.GatewayModels(ctx)
	if len(models) != 2 || models[0].ID == models[1].ID || len(o.GatewayModels(other)) != 1 {
		t.Fatal(models)
	}
	run, _, end, err := o.BeginUse(ctx, cfg.Provider, "team")
	if err != nil {
		t.Fatal(err)
	}
	defer end()
	token := o.NvidiaGrant(run, models[0].ID)
	route := strings.TrimPrefix(models[0].ID, "nvidia-team/")
	keys, err := pool.Targets(ctx, token, route)
	if err != nil || len(keys) != 1 || keys[0].Model != "vendor/chat" || keys[0].Key != "secret-test-123456" {
		t.Fatal("routing mismatch")
	}
	if _, err = pool.Targets(ctx, token, strings.TrimPrefix(models[1].ID, "nvidia-team/")); err == nil {
		t.Fatal("changed billing scope")
	}
	edit.Personal = true
	edit.Action = "edit"
	edit.ID = rows[0].ID
	edit.Key = ""
	edit.Shares = []string{iris.Email}
	if _, err = pool.Edit(ctx, bob, edit); err != nil || len(o.GatewayModels(other)) != 2 {
		t.Fatal("share failed", err)
	}
	edit.BaseURL = "https://attacker.test"
	if _, err = pool.Edit(ctx, bob, edit); err == nil {
		t.Fatal("forwarded stored key to new host")
	}
	users[iris.Email]++
	if len(o.GatewayModels(other)) != 1 {
		t.Fatal("new registration inherited shared key")
	}
	users[bob.Email]++
	if len(o.GatewayModels(ctx)) != 1 {
		t.Fatal("new registration inherited private key")
	}
}

func TestPersonalDeviceOwnershipAndRevocation(t *testing.T) {
	users := assignmentUsers{"iris@example.test": 1, "bob@example.test": 2}
	o, err := auth.OpenOwnership(t.TempDir(), users, users, nil)
	if err != nil {
		t.Fatal(err)
	}
	f := authNewAccountFakes(auth.AccountSet{}, authTestCredential("host", "token"))
	cfg := f.config()
	svc, err := auth.NewAccountVault(o, o).Open(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	b := auth.NewDeviceBinding[struct{}](cfg.Provider, nil).WithAccounts(svc)
	bob := coreaccess.Caller{Email: "bob@example.test"}
	ctx := coreaccess.ContextWithActor(t.Context(), coreaccess.UserActor(bob.Email))
	other := coreaccess.ContextWithActor(t.Context(), coreaccess.UserActor("iris@example.test"))
	if _, err = b.PersonalLogin(ctx); err != nil {
		t.Fatal(err)
	}
	f.flow.login(t, 0).finishWith(authTestCredential("private", "token"), nil)
	if _, err = svc.FinishLogin(nil, ""); err != nil {
		t.Fatal(err)
	}
	pool := auth.NewNvidiaPool(o)
	rows, err := pool.PersonalAccounts(ctx, bob, "", nil)
	if err != nil || len(rows) != 1 || svc.AccountsSnapshot().ActiveAccountID != "" {
		t.Fatal(rows, err)
	}
	id := svc.AccountsSnapshot().Items[0].ID
	if svc.RequireRunAccess(ctx, id) != nil || svc.RequireRunAccess(other, id) == nil {
		t.Fatal("wrong owner")
	}
	if _, err = pool.PersonalAccounts(ctx, bob, rows[0].ID, []string{"iris@example.test"}); err != nil {
		t.Fatal(err)
	}
	run, _, end, err := o.BeginUse(other, cfg.Provider, id)
	if err != nil {
		t.Fatal(err)
	}
	defer end()
	if _, err = pool.PersonalAccounts(ctx, bob, rows[0].ID, nil); err != nil || run.Err() == nil || svc.RequireRunAccess(other, id) == nil {
		t.Fatal("grant survived revocation")
	}
}

func TestPersonalCodeCannotReplaceAnotherLogin(t *testing.T) {
	users := assignmentUsers{"iris@example.test": 1, "bob@example.test": 2}
	o, err := auth.OpenOwnership(t.TempDir(), users, users, nil)
	if err != nil {
		t.Fatal(err)
	}
	f := authNewAccountFakes(auth.AccountSet{}, authTestCredential("host", "token"))
	cfg := f.config()
	cfg.ReplacePendingLogin = true
	svc, err := auth.NewAccountVault(o, o).Open(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}
	b := auth.NewCodeBinding(cfg.Provider, nil).WithAccounts(svc)
	ctx := coreaccess.ContextWithActor(t.Context(), coreaccess.UserActor("bob@example.test"))
	other := coreaccess.ContextWithActor(t.Context(), coreaccess.UserActor("iris@example.test"))
	if _, err = b.PersonalLogin(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err = b.PersonalLogin(other); err == nil {
		t.Fatal("replaced another login")
	}
	if err = b.PersonalCode(other, "test"); err != coreaccess.ErrDenied {
		t.Fatal("code not bound to registration", err)
	}
}
