package transport

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"math"
	"net"
	"net/http"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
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
	if n.Transport == nil {
		n.Transport = GatewayTransport()
	}
	mux.HandleFunc("POST /api/admin/nvidia", n.edit)
	mux.HandleFunc("POST /api/opencode/personal-accounts", func(w http.ResponseWriter, r *http.Request) {
		caller, ok := coretransport.RequireCaller(w, r)
		if !ok {
			return
		}
		var input struct {
			ID     string   `json:"id"`
			Shares []string `json:"shares"`
		}
		if coretransport.DecodeJSON(r, 8192, &input) != nil {
			coretransport.SendErr(w, 400, "invalid request")
			return
		}
		result, err := n.Pool.PersonalAccounts(r.Context(), caller, input.ID, input.Shares)
		if err != nil {
			coretransport.SendErr(w, 400, "Check the account and recipient emails.")
			return
		}
		coretransport.SendJSON(w, 200, result)
	})
	mux.HandleFunc("POST /api/opencode/connections", n.edit)
	mux.HandleFunc("POST /inference/nvidia/v1/chat/completions", n.complete)
}

// edit returns redacted key metadata only.
func (n NvidiaRoutes) edit(w http.ResponseWriter, r *http.Request) {
	caller, ok := coretransport.RequireCaller(w, r)
	if !ok {
		return
	}
	personal := r.URL.Path == "/api/opencode/connections"
	if !personal && !caller.IsAdmin {
		coretransport.SendErr(w, 403, "admin only")
		return
	}
	var edit auth.NvidiaEdit
	if coretransport.DecodeJSON(r, 8192, &edit) != nil {
		coretransport.SendErr(w, 400, "invalid request")
		return
	}
	edit.Personal = personal
	keys, err := n.Pool.Edit(r.Context(), caller, edit)
	if err != nil {
		coretransport.SendErr(w, 400, "Check the API key, HTTPS base URL, model list, recipients and unique label. Changing a URL requires a new key.")
		return
	}
	coretransport.SendJSON(w, 200, keys)
}

// complete retries only before forwarding the first byte of the selected model.
func (n NvidiaRoutes) complete(w http.ResponseWriter, r *http.Request) {
	grant := r.Header.Get("X-Remote-Grant")
	if grant == "" {
		if token, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer "); ok {
			grant = token
			r.Header.Set("X-Remote-Client", "cline")
		}
	}
	if !n.Pool.GrantActive(grant) {
		coretransport.SendErr(w, 403, "active model grant required")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 16<<20))
	var payload map[string]json.RawMessage
	var route string
	if err != nil || json.Unmarshal(data, &payload) != nil || json.Unmarshal(payload["model"], &route) != nil || route == "" {
		coretransport.SendErr(w, 400, "invalid request")
		return
	}
	keys, err := n.Pool.Targets(r.Context(), grant, route)
	if err != nil {
		coretransport.SendErr(w, 403, "active model grant required")
		return
	}
	if len(keys) == 0 {
		modelError(w, r, 400, "No authorized key supports this model. Refresh models or check connections.")
		return
	}
	transport := n.Transport
	client := http.Client{Transport: transport, Timeout: 15 * time.Minute, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	var earliest time.Time
	model := keys[0].Model
	payload["model"], _ = json.Marshal(model)
	data, err = json.Marshal(payload)
	if err != nil {
		coretransport.SendErr(w, 400, "invalid request")
		return
	}
	for i, target := range keys {
		key := target.Key
		more := i+1 < len(keys)
		limit := 90 * time.Second
		if until := n.Pool.AvailableAt(key); until.After(time.Now()) {
			if earliest.IsZero() || until.Before(earliest) {
				earliest = until
			}
			continue
		}
		req, err := http.NewRequestWithContext(r.Context(), http.MethodPost, target.BaseURL+"/chat/completions", bytes.NewReader(data))
		if err != nil {
			coretransport.SendErr(w, 500, "request failed")
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+key)
		ctx, cancel := context.WithCancel(r.Context())
		if string(payload["stream"]) == "true" {
			req.Header.Set("Accept", "text/event-stream")
		}
		timer := time.AfterFunc(limit, cancel)
		resp, err := client.Do(req.WithContext(ctx))
		if err == nil && resp.StatusCode == 200 {
			reader := bufio.NewReader(resp.Body)
			_, err = reader.Peek(1)
			if err != nil {
				resp.Body.Close()
			} else {
				resp.Body = struct {
					io.Reader
					io.Closer
				}{reader, resp.Body}
			}
		}
		timer.Stop()
		if err != nil {
			cancel()
			if r.Context().Err() != nil {
				return
			}
			if more {
				continue
			}
			modelError(w, r, 408, "Provider did not respond. Please try again shortly.")
			return
		}
		status := resp.StatusCode
		if status == 429 || status == 402 {
			until := retryTime(resp.Header.Get("Retry-After"))
			n.Pool.Pause(key, until)
			if earliest.IsZero() || until.Before(earliest) {
				earliest = until
			}
			resp.Body.Close()
			cancel()
			continue
		}
		if (status == 401 || status == 403 || status == 404 || status == 408 || status >= 500) && more {
			resp.Body.Close()
			cancel()
			continue
		}
		defer cancel()
		defer resp.Body.Close()
		if retry := resp.Header.Get("Retry-After"); retry != "" {
			w.Header().Set("Retry-After", retry)
		}
		if status < 200 || status >= 300 {
			if status < 400 {
				status = 502
			}
			modelError(w, r, status, "Provider request failed ("+strconv.Itoa(status)+").")
			return
		}
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Nvidia-Model", model)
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
	seconds := max(1, int(math.Ceil(time.Until(earliest).Seconds())))
	w.Header().Set("Retry-After", strconv.Itoa(seconds))
	modelError(w, r, 429, "All compatible keys are limited. Retry in "+strconv.Itoa(seconds)+" seconds.")
}

// modelError uses the OpenAI-compatible error envelope expected by OpenCode.
func modelError(w http.ResponseWriter, r *http.Request, status int, message string) {
	// OpenCode retries 408, 429 and 5xx indefinitely. Only the gateway
	// should decide whether a turn may be replayed on another key.
	if client := r.Header.Get("X-Remote-Client"); (client == "opencode" || client == "cline") && (status == 408 || status == 429 || status >= 500) {
		status = http.StatusBadRequest
	}
	coretransport.SendJSON(w, status, map[string]any{"error": map[string]string{"message": message}})
}

// retryTime accepts both HTTP forms and falls back to a short probe interval.
func retryTime(value string) time.Time {
	now := time.Now()
	value = strings.TrimSpace(value)
	if seconds, err := strconv.ParseUint(value, 10, 32); err == nil && seconds > 0 {
		return now.Add(time.Duration(seconds) * time.Second)
	}
	if date, err := http.ParseTime(value); err == nil && date.After(now) {
		return date
	}
	return now.Add(time.Minute)
}

// GatewayTransport validates the actual dial address, including DNS changes.
// Never use a proxy or follow redirects with a user's bearer token.
func GatewayTransport() http.RoundTripper {
	return &http.Transport{DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil || port != "443" {
			return nil, auth.ErrNvidiaEdit
		}
		ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip", host)
		if err != nil {
			return nil, err
		}
		for _, ip := range ips {
			ip = ip.Unmap()
			if !ip.Is4() || !ip.IsGlobalUnicast() || ip.IsPrivate() || netip.MustParsePrefix("100.64.0.0/10").Contains(ip) || netip.MustParsePrefix("198.18.0.0/15").Contains(ip) || ip.String() == "168.63.129.16" {
				continue
			}
			dialer := net.Dialer{Timeout: 5 * time.Second}
			if conn, err := dialer.DialContext(ctx, "tcp4", net.JoinHostPort(ip.String(), port)); err == nil {
				return conn, nil
			}
		}
		return nil, auth.ErrNvidiaEdit
	}, TLSHandshakeTimeout: 6 * time.Second, IdleConnTimeout: 60 * time.Second, MaxConnsPerHost: 12, MaxResponseHeaderBytes: 65536}
}

var modelName = regexp.MustCompile("^[a-zA-Z0-9][a-zA-Z0-9._:/@+-]{0,159}$")

// GatewayDiscovery builds an authenticated catalog reader for the host gateway.
func GatewayDiscovery(rt http.RoundTripper) func(context.Context, string, string) ([]string, error) {
	if rt == nil {
		rt = GatewayTransport()
	}
	return func(ctx context.Context, base, key string) ([]string, error) {
		req, err := http.NewRequestWithContext(ctx, "GET", base+"/models", nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+key)
		client := http.Client{Timeout: 7 * time.Second, Transport: rt, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		resp, err := client.Do(req)
		if err != nil {
			return nil, auth.ErrNvidiaEdit
		}
		defer resp.Body.Close()
		var list struct {
			Data []struct {
				ID           string
				Type         string
				Architecture struct {
					Output []string `json:"output_modalities"`
				}
			}
		}
		if resp.StatusCode != 200 || json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(&list) != nil {
			return nil, auth.ErrNvidiaEdit
		}
		var ids []string
		for _, item := range list.Data {
			id := strings.ToLower(item.ID)
			if !modelName.MatchString(item.ID) || strings.Contains(id, "embed") || strings.Contains(id, "rerank") || strings.Contains(id, "whisper") || strings.Contains(id, "moderation") || strings.Contains(id, "tts-") || strings.Contains(id, "image-") || strings.Contains(id, "dall-e") || strings.Contains(id, "realtime") || strings.Contains(id, "transcribe") || strings.HasPrefix(id, "sora-") || len(item.Architecture.Output) > 0 && !slices.Contains(item.Architecture.Output, "text") {
				continue
			}
			ids = append(ids, item.ID)
			if len(ids) >= 1500 {
				break
			}
		}
		if len(ids) == 0 {
			return nil, auth.ErrNvidiaEdit
		}
		slices.Sort(ids)
		return slices.Compact(ids), nil
	}

}
