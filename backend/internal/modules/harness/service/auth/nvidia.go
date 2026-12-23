package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	coreaccess "github.com/futrx-com/remote.futrx.com/internal/core/access"
)

// NvidiaPool manages the ordered host-only keys separately from user logins.
type NvidiaPool struct {
	owners   *Ownership
	Discover func(context.Context, string, string) ([]string, error)
	catalog  map[[32]byte][]string
	mu       sync.Mutex
	paused   map[[32]byte]time.Time
}

// NvidiaKey exposes only metadata.
type NvidiaKey struct {
	Provider string   `json:"provider"`
	BaseURL  string   `json:"baseUrl"`
	Multi    float64  `json:"multi"`
	Shares   []string `json:"shares,omitempty"`
	Count    int      `json:"count"`
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Disabled bool     `json:"disabled"`
}

// NvidiaEdit describes one administrator action.
type NvidiaEdit struct {
	Personal bool     `json:"personal"`
	Provider string   `json:"provider"`
	BaseURL  string   `json:"baseUrl"`
	Multi    float64  `json:"multi"`
	Shares   []string `json:"shares"`
	Action   string   `json:"action"`
	ID       string   `json:"id"`
	Label    string   `json:"label"`
	Key      string   `json:"key"`
}

// gatewayEntry is the encrypted connection payload.
type gatewayEntry struct {
	Secret       string
	Provider     string
	BaseURL      string
	Multi        float64
	Owner        string
	Registration int64
	Shares       map[string]int64
	Models       []string
}

// GatewayTarget carries a single authorized upstream attempt.
type GatewayTarget struct {
	Key     string
	BaseURL string
	Model   string
}

// gatewayRow associates an enabled key with its billing source.
type gatewayRow struct {
	entry  gatewayEntry
	source string
}

// PersonalAccount exposes an owned login and its explicit recipients.
type PersonalAccount struct {
	ID     string   `json:"id"`
	Label  string   `json:"label"`
	Shares []string `json:"shares"`
}

// NewNvidiaPool shares the existing private credential store.
func NewNvidiaPool(owners *Ownership) *NvidiaPool {
	pool := &NvidiaPool{owners: owners, catalog: make(map[[32]byte][]string), paused: make(map[[32]byte]time.Time)}
	owners.gateway = pool
	return pool
}

// Edit updates keys owned by the caller or managed for the client.
func (p *NvidiaPool) Edit(ctx context.Context, caller coreaccess.Caller, edit NvidiaEdit) ([]NvidiaKey, error) {
	var owner string
	var stamp int64
	if edit.Personal {
		owner = caller.Email
		registered, ok, err := p.owners.directory.Registration(ctx, owner)
		if err != nil || !ok || owner == "" {
			return nil, coreaccess.ErrDenied
		}
		stamp = registered
	} else if !caller.IsAdmin {
		return nil, coreaccess.ErrDenied
	}
	shares := make(map[string]int64)
	for _, email := range edit.Shares {
		email = coreaccess.NormalizeEmail(email)
		reg, ok, err := p.owners.directory.Registration(ctx, email)
		if err != nil || !ok || email == owner || email == "" {
			return nil, ErrNvidiaEdit
		}
		shares[email] = reg
	}
	var update gatewayEntry
	if edit.Action == "add" || edit.Action == "edit" || edit.Action == "test" {
		label, err := normalizeAccountLabel(edit.Label)
		if err != nil {
			return nil, err
		}
		edit.Label = label
		if edit.Provider == "" {
			edit.Provider = "NVIDIA"
		}
		provider, err := normalizeAccountLabel(edit.Provider)
		if err != nil {
			return nil, err
		}
		if edit.BaseURL == "" && provider == "NVIDIA" {
			edit.BaseURL = defaultBase
		}
		base := strings.TrimRight(strings.TrimSpace(edit.BaseURL), "/")
		if edit.Multi == 0 {
			edit.Multi = 1
		}
		if !validBase(base) || edit.Multi <= 0 || edit.Multi > 10000 {
			return nil, ErrNvidiaEdit
		}
		update = gatewayEntry{Secret: edit.Key, Provider: provider, BaseURL: base, Multi: edit.Multi, Owner: owner, Registration: stamp, Shares: shares}
		if edit.Action != "edit" || edit.Key != "" {
			if len(edit.Key) < 16 || len(edit.Key) > 4096 || strings.Contains(edit.Key, "://") || strings.ContainsAny(edit.Key, " \t\r\n") {
				return nil, ErrNvidiaEdit
			}
			update.Models, err = p.discover(ctx, update)
			if err != nil {
				return nil, ErrNvidiaEdit
			}
			if edit.Action == "test" {
				return []NvidiaKey{{Count: len(update.Models)}}, nil
			}
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	set, err := p.owners.HarnessAccounts(ctx, nvidiaPoolID)
	if err != nil {
		return nil, err
	}
	entries := make(map[string]gatewayEntry)
	var indices []int
	index, previous := -1, -1
	for i, row := range set.Accounts {
		e, err := p.decode(row)
		if err != nil {
			return nil, err
		}
		if e.Owner != owner || e.Registration != stamp {
			continue
		}
		if row.ID == edit.ID {
			index = i
			if len(indices) > 0 {
				previous = indices[len(indices)-1]
			}
		} else if update.Provider != "" && (strings.EqualFold(row.Label, edit.Label) || e.Secret == edit.Key && e.BaseURL == update.BaseURL) {
			return nil, ErrDuplicateLogin
		}
		entries[row.ID] = e
		indices = append(indices, i)
	}
	if edit.Action != "add" && edit.Action != "list" && index < 0 {
		return nil, ErrAccountNotFound
	}
	switch edit.Action {
	case "list":
	case "add":
		if len(indices) >= 32 || edit.ID != "" {
			return nil, ErrNvidiaEdit
		}
		id := rand.Text()
		entries[id] = update
		set.Accounts = append(set.Accounts, AccountRecord{ID: id, Label: edit.Label})
	case "edit":
		old := entries[edit.ID]
		if update.Secret == "" {
			if old.BaseURL != update.BaseURL {
				return nil, ErrNvidiaEdit
			}
			update.Secret = old.Secret
			update.Models = old.Models
		}
		entries[edit.ID] = update
		set.Accounts[index].Label = edit.Label
	case "remove":
		set.Accounts = slices.Delete(set.Accounts, index, index+1)
	case "disable":
		set.Accounts[index].PlanType = "disabled"
	case "enable":
		set.Accounts[index].PlanType = ""
	case "up":
		if previous >= 0 {
			set.Accounts[previous], set.Accounts[index] = set.Accounts[index], set.Accounts[previous]
		}
	default:
		return nil, ErrNvidiaEdit
	}
	result := []NvidiaKey{}
	for i, row := range set.Accounts {
		e, ok := entries[row.ID]
		if !ok {
			continue
		}
		if edit.Action != "list" {
			if current := p.catalog[cacheKey(e)]; len(current) > 0 {
				e.Models = current
			}
			raw, err := p.encode(row.ID, e)
			if err != nil {
				return nil, err
			}
			set.Accounts[i].Credential = raw
		}
		result = append(result, NvidiaKey{ID: row.ID, Label: row.Label, Provider: e.Provider, BaseURL: e.BaseURL, Multi: e.Multi, Shares: slices.Sorted(maps.Keys(e.Shares)), Disabled: row.PlanType != "", Count: len(e.Models)})
	}
	if edit.Action != "list" {
		p.owners.mu.Lock()
		defer p.owners.mu.Unlock()
		next := p.owners.owners
		next.Revision++
		if err = p.owners.SaveOwners(ctx, next, nvidiaPoolID, &set); err != nil {
			return nil, err
		}
		p.owners.owners = next
		for _, e := range entries {
			if _, ok := p.catalog[cacheKey(e)]; !ok {
				p.catalog[cacheKey(e)] = e.Models
			}
		}
		if len(p.catalog) > 2048 {
			clear(p.catalog)
		}
	}
	return result, nil
}

// Pause defers a limited key across turns without retaining its secret.
func (p *NvidiaPool) Pause(key string, until time.Time) {
	p.mu.Lock()
	defer p.mu.Unlock()
	id := sha256.Sum256([]byte(key))
	for k, t := range p.paused {
		if time.Now().After(t) {
			delete(p.paused, k)
		}
	}
	if p.paused[id].Before(until) {
		p.paused[id] = until
	}
}

// AvailableAt returns the upstream cooldown for a single enabled key.
func (p *NvidiaPool) AvailableAt(key string) time.Time {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.paused[sha256.Sum256([]byte(key))]
}

var basePath = regexp.MustCompile("^(/[a-zA-Z0-9._~-]+)*$")

// validBase accepts only HTTPS origins and simple paths.
func validBase(base string) bool {
	u, err := url.Parse(base)
	return err == nil && len(base) <= 300 && u.Scheme == "https" && u.User == nil && u.Hostname() != "" && u.Host == u.Hostname() && base == "https://"+u.Host+u.Path && basePath.MatchString(u.Path) && !strings.Contains(u.Path, "..")
}

// discover uses the same host validation for new and previously saved keys.
func (p *NvidiaPool) discover(ctx context.Context, e gatewayEntry) ([]string, error) {
	if !validBase(e.BaseURL) || p.Discover == nil {
		return nil, ErrNvidiaEdit
	}
	return p.Discover(ctx, e.BaseURL, e.Secret)
}

// decode reads sealed records and the original NVIDIA key format.
func (p *NvidiaPool) decode(row AccountRecord) (gatewayEntry, error) {
	var e gatewayEntry
	if json.Unmarshal(row.Credential, &e.Secret) == nil && e.Secret != "" {
		e.Provider = "NVIDIA"
		e.BaseURL = defaultBase
		e.Multi = 1
		e.Models = []string{defaultModel}
		return e, nil
	}
	var encrypted struct{ Sealed []byte }
	if json.Unmarshal(row.Credential, &encrypted) != nil {
		return e, ErrNvidiaEdit
	}
	box, err := p.owners.GatewayCipher(false)
	if err != nil {
		return e, err
	}
	raw, err := box.Open(nil, nil, encrypted.Sealed, []byte(row.ID))
	if err != nil {
		return e, err
	}
	err = json.Unmarshal(raw, &e)
	return e, err
}

// encode binds encrypted credentials to their stable record ID.
func (p *NvidiaPool) encode(id string, e gatewayEntry) (json.RawMessage, error) {
	box, err := p.owners.GatewayCipher(true)
	if err != nil {
		return nil, err
	}
	raw, err := json.Marshal(e)
	if err != nil {
		return nil, err
	}
	return json.Marshal(struct{ Sealed []byte }{box.Seal(nil, nil, raw, []byte(id))})
}

// source verifies both registrations before exposing a shared key.
func (e gatewayEntry) source(ctx context.Context, o *Ownership, email string, registration int64) string {
	if e.Owner == "" {
		if len(e.Shares) == 0 {
			return "Client"
		}
		if stamp, ok := e.Shares[email]; ok && stamp == registration {
			return "Assigned"
		}
		return ""
	}
	if e.Owner == email && e.Registration == registration {
		return "Personal"
	}
	if stamp, ok := e.Shares[email]; ok && stamp == registration {
		created, found, err := o.directory.Registration(ctx, e.Owner)
		if err == nil && found && created == e.Registration {
			return "Shared with me"
		}
	}
	return ""
}

// route separates client, personal and explicitly shared spending even for identical model names.
func (e gatewayEntry) route(source, model string) string {
	if source == "Client" && e.BaseURL == defaultBase && model == defaultModel {
		return defaultRoute
	}
	return fmt.Sprintf("ai-%x", sha256.Sum256([]byte(fmt.Sprintf("%s|%s|%d|%s|%s", source, e.Owner, e.Registration, e.BaseURL, model))))[:27]
}

// visible filters keys before probing any provider.
func (p *NvidiaPool) visible(ctx context.Context, email string) ([]gatewayRow, error) {
	stamp, ok, err := p.owners.directory.Registration(ctx, email)
	if err != nil || !ok || email == "" {
		return nil, coreaccess.ErrDenied
	}
	set, err := p.owners.HarnessAccounts(ctx, nvidiaPoolID)
	if err != nil {
		return nil, err
	}
	var rows []gatewayRow
	for _, r := range set.Accounts {
		if r.PlanType != "" {
			continue
		}
		e, err := p.decode(r)
		if err != nil {
			return nil, err
		}
		if source := e.source(ctx, p.owners, email, stamp); source != "" {
			rows = append(rows, gatewayRow{e, source})
		}
	}
	return rows, nil
}

// cacheKey keeps bearer tokens out of the model cache index.
func cacheKey(e gatewayEntry) [32]byte { return sha256.Sum256([]byte(e.BaseURL + "\x00" + e.Secret)) }

// models uses saved discovery results until a live catalog is available.
func (p *NvidiaPool) models(e gatewayEntry) []string {
	p.mu.Lock()
	defer p.mu.Unlock()
	if ids := p.catalog[cacheKey(e)]; len(ids) > 0 {
		return ids
	}
	return e.Models
}

// GrantActive rejects untrusted traffic before buffering a chat request.
func (p *NvidiaPool) GrantActive(token string) bool {
	email, _ := p.owners.gatewayGrant(token)
	return email != ""
}

// Targets rechecks ownership on each call. A project cannot choose a different billing source.
func (p *NvidiaPool) Targets(ctx context.Context, token, model string) ([]GatewayTarget, error) {
	email, route := p.owners.gatewayGrant(token)
	if email == "" || route != model {
		return nil, coreaccess.ErrDenied
	}
	rows, err := p.visible(ctx, email)
	if err != nil {
		return nil, err
	}
	var targets []GatewayTarget
	for _, row := range rows {
		e := row.entry
		for _, id := range p.models(e) {
			if e.route(row.source, id) == route {
				targets = append(targets, GatewayTarget{e.Secret, e.BaseURL, id})
				break
			}
		}
	}
	return targets, nil
}

// PersonalAccounts binds recipients to a registration. Changing the list cancels active grants.
func (p *NvidiaPool) PersonalAccounts(ctx context.Context, caller coreaccess.Caller, id string, emails []string) ([]PersonalAccount, error) {
	o := p.owners
	o.mu.Lock()
	defer o.mu.Unlock()
	added, ok, err := o.directory.Registration(ctx, caller.Email)
	if err != nil || !ok || caller.Email == "" {
		return nil, coreaccess.ErrDenied
	}
	owns := func(key string) bool {
		a := o.owners.Entries[key]
		return a.Personal && a.Email == caller.Email && a.AddedAt == added && !o.options[key].Duplicate
	}
	if id != "" {
		if !owns(id) {
			return nil, coreaccess.ErrDenied
		}
		recipients := map[string]int64{}
		for _, email := range emails {
			email = coreaccess.NormalizeEmail(email)
			stamp, ok, err := o.directory.Registration(ctx, email)
			if err != nil || !ok || email == caller.Email {
				return nil, coreaccess.ErrDenied
			}
			recipients[email] = stamp
		}
		next := o.owners
		next.Revision++
		next.Entries = maps.Clone(next.Entries)
		owner := next.Entries[id]
		raw, _ := json.Marshal(recipients)
		owner.Recipients = string(raw)
		next.Entries[id] = owner
		if err := o.SaveOwners(ctx, next, "", nil); err != nil {
			return nil, err
		}
		o.publish(next)
	}
	result := []PersonalAccount{}
	for _, key := range slices.Sorted(maps.Keys(o.options)) {
		if !owns(key) {
			continue
		}
		var recipients map[string]int64
		_ = json.Unmarshal([]byte(o.owners.Entries[key].Recipients), &recipients)
		item := o.options[key]
		result = append(result, PersonalAccount{key, string(item.Provider) + " · " + item.Label, slices.Sorted(maps.Keys(recipients))})
	}
	return result, nil
}
