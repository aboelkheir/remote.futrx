package auth

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"strings"
	"sync"

	coreaccess "github.com/futrx-com/remote.futrx.com/internal/core/access"
)

// NvidiaPool manages the ordered host-only keys separately from user logins.
type NvidiaPool struct {
	owners *Ownership
	mu     sync.Mutex
}

// NvidiaKey exposes only metadata.
type NvidiaKey struct {
	ID       string `json:"id"`
	Label    string `json:"label"`
	Disabled bool   `json:"disabled"`
}

// NvidiaEdit describes one administrator action.
type NvidiaEdit struct {
	Action string `json:"action"`
	ID     string `json:"id"`
	Label  string `json:"label"`
	Key    string `json:"key"`
}

// NewNvidiaPool shares the existing private credential store.
func NewNvidiaPool(owners *Ownership) *NvidiaPool { return &NvidiaPool{owners: owners} }

// Edit validates permissions before reading or changing the pool.
func (p *NvidiaPool) Edit(ctx context.Context, caller coreaccess.Caller, edit NvidiaEdit) ([]NvidiaKey, error) {
	if !caller.IsAdmin {
		return nil, coreaccess.ErrDenied
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	set, err := p.owners.Store.HarnessAccounts(ctx, nvidiaPoolID)
	if err != nil {
		return nil, err
	}
	rows := set.Accounts
	switch edit.Action {
	case "list":
	case "add":
		label, err := normalizeAccountLabel(edit.Label)
		if err != nil || ensureUniqueLabel(set, label, "") != nil || len(edit.Key) < 16 || strings.ContainsAny(edit.Key, " \t\n\r") {
			return nil, ErrNvidiaEdit
		}
		raw, _ := json.Marshal(edit.Key)
		for _, r := range rows {
			if string(raw) == string(r.Credential) {
				return nil, ErrDuplicateLogin
			}
		}
		rows = append(rows, AccountRecord{ID: rand.Text(), Label: label, Credential: raw})
	default:
		i := 0
		for i < len(rows) && rows[i].ID != edit.ID {
			i++
		}
		if i == len(rows) {
			return nil, ErrAccountNotFound
		}
		switch edit.Action {
		case "remove":
			rows = append(rows[:i], rows[i+1:]...)
		case "disable":
			rows[i].PlanType = "disabled"
		case "enable":
			rows[i].PlanType = ""
		case "up":
			if i > 0 {
				rows[i-1], rows[i] = rows[i], rows[i-1]
			}
		default:
			return nil, ErrNvidiaEdit
		}
	}
	if edit.Action != "list" {
		set.Accounts = rows
		if err := p.owners.Store.SaveHarnessAccounts(ctx, nvidiaPoolID, set); err != nil {
			return nil, err
		}
	}
	result := make([]NvidiaKey, 0, len(rows))
	for _, r := range rows {
		result = append(result, NvidiaKey{ID: r.ID, Label: r.Label, Disabled: r.PlanType == "disabled"})
	}
	return result, nil
}

// Keys releases enabled keys only to the server gateway for an active turn.
func (p *NvidiaPool) Keys(ctx context.Context, grant string) ([]string, error) {
	if grant == "" || !p.owners.hasNvidiaGrant(grant) {
		return nil, coreaccess.ErrDenied
	}
	set, err := p.owners.Store.HarnessAccounts(ctx, nvidiaPoolID)
	if err != nil {
		return nil, err
	}
	var keys []string
	for _, row := range set.Accounts {
		var key string
		if row.PlanType == "" && json.Unmarshal(row.Credential, &key) == nil && key != "" {
			keys = append(keys, key)
		}
	}
	return keys, nil
}
