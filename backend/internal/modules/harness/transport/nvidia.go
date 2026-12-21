package transport

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	coretransport "github.com/futrx-com/remote.futrx.com/internal/core/transport"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service/auth"
)

// NvidiaRoutes keeps upstream credentials out of project containers.
type NvidiaRoutes struct {
	Pool      *auth.NvidiaPool
	Transport http.RoundTripper
}

// RegisterRoutes mounts the admin key manager and the turn-authorized model endpoint.
func (n NvidiaRoutes) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/admin/nvidia", n.edit)
	mux.HandleFunc("POST /inference/nvidia/v1/chat/completions", n.complete)
}

// edit returns redacted key metadata only.
func (n NvidiaRoutes) edit(w http.ResponseWriter, r *http.Request) {
	caller, ok := coretransport.RequireCaller(w, r)
	if !ok {
		return
	}
	if !caller.IsAdmin {
		coretransport.SendErr(w, 403, "admin only")
		return
	}
	var edit auth.NvidiaEdit
	if coretransport.DecodeJSON(r, 8192, &edit) != nil {
		coretransport.SendErr(w, 400, "invalid request")
		return
	}
	keys, err := n.Pool.Edit(r.Context(), caller, edit)
	if err != nil {
		coretransport.SendErr(w, 400, "Check the key and choose a unique label.")
		return
	}
	coretransport.SendJSON(w, 200, keys)
}

// complete retries only explicit temporary gateway failures before streaming.
// Quota responses propagate directly to the client, including Retry-After.
func (n NvidiaRoutes) complete(w http.ResponseWriter, r *http.Request) {
	keys, err := n.Pool.Keys(r.Context(), r.Header.Get("X-Remote-Grant"))
	if err != nil {
		coretransport.SendErr(w, 403, "active NVIDIA grant required")
		return
	}
	if len(keys) == 0 {
		coretransport.SendErr(w, 503, "no NVIDIA key enabled")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<20))
	var payload map[string]json.RawMessage
	if err != nil || json.Unmarshal(data, &payload) != nil || string(payload["model"]) != `"moonshotai/kimi-k3.1-pro"` {
		coretransport.SendErr(w, 400, "invalid Kimi request")
		return
	}
	data, err = json.Marshal(payload)
	if err != nil {
		coretransport.SendErr(w, 400, "invalid request")
		return
	}
	client := http.Client{Transport: n.Transport, Timeout: 15 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	for i, key := range keys {
		req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, "https://integrate.api.nvidia.com/v1/chat/completions", bytes.NewReader(data))
		if err != nil {
			coretransport.SendErr(w, 500, "request failed")
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+key)
		resp, err := client.Do(req)
		if err != nil {
			coretransport.SendErr(w, 502, "NVIDIA unavailable")
			return
		}
		status := resp.StatusCode
		if (status == 502 || status == 503 || status == 504) && i+1 < len(keys) {
			resp.Body.Close()
			continue
		}
		defer resp.Body.Close()
		if retry := resp.Header.Get("Retry-After"); retry != "" {
			w.Header().Set("Retry-After", retry)
		}
		if status < 200 || status >= 300 {
			if status < 400 {
				status = 502
			}
			coretransport.SendErr(w, status, "NVIDIA request failed")
			return
		}
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(status)
		buf := make([]byte, 32<<10)
		for {
			count, readErr := resp.Body.Read(buf)
			if count > 0 {
				if _, err = w.Write(buf[:count]); err != nil {
					return
				}
				_ = http.NewResponseController(w).Flush()
			}
			if readErr != nil {
				return
			}
		}
	}
}
