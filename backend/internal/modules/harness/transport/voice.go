package transport

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"path/filepath"
	"strings"
	"time"

	coretransport "github.com/futrx-com/remote.futrx.com/internal/core/transport"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service/auth"
)

// VoiceRoutes keeps the owner's transcription key on the server.
type VoiceRoutes struct {
	Store  auth.APIKeyStore
	Client *http.Client
}

// RegisterRoutes mounts settings and the authenticated audio endpoint.
func (h VoiceRoutes) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/voice/transcription", h.transcribe)
	mux.HandleFunc("/api/admin/voice/api-key", h.settings)
}

// settings lets administrators rotate the write-only key.
func (h VoiceRoutes) settings(w http.ResponseWriter, r *http.Request) {
	caller, ok := coretransport.RequireCaller(w, r)
	if !ok {
		return
	}
	if !caller.IsAdmin {
		coretransport.SendErr(w, http.StatusForbidden, "admin only")
		return
	}
	switch r.Method {
	case http.MethodGet:
	case http.MethodPut:
		var body struct {
			APIKey string `json:"apiKey"`
		}
		if err := coretransport.DecodeJSON(r, 8192, &body); err != nil || strings.TrimSpace(body.APIKey) == "" || len(body.APIKey) > 4096 {
			coretransport.SendErr(w, http.StatusBadRequest, "A valid API key is required")
			return
		}
		if err := h.Store.SaveHarnessAPIKey(r.Context(), "voice", body.APIKey); err != nil {
			coretransport.SendErr(w, http.StatusInternalServerError, "Could not save API key")
			return
		}
	case http.MethodDelete:
		if err := h.Store.DeleteHarnessAPIKey(r.Context(), "voice"); err != nil {
			coretransport.SendErr(w, http.StatusInternalServerError, "Could not remove API key")
			return
		}
	default:
		coretransport.SendErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	key, err := h.Store.HarnessAPIKey(r.Context(), "voice")
	if err != nil {
		coretransport.SendErr(w, http.StatusInternalServerError, "Could not read API key status")
		return
	}
	coretransport.SendJSON(w, http.StatusOK, map[string]bool{"configured": key != ""})
}

// transcribe forwards a bounded audio file without persisting it.
func (h VoiceRoutes) transcribe(w http.ResponseWriter, r *http.Request) {
	if _, ok := coretransport.RequireCaller(w, r); !ok {
		return
	}
	if r.Method != http.MethodPost {
		coretransport.SendErr(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	key, err := h.Store.HarnessAPIKey(r.Context(), "voice")
	if err != nil {
		coretransport.SendErr(w, http.StatusInternalServerError, "Could not read voice settings")
		return
	}
	if key == "" {
		coretransport.SendErr(w, http.StatusServiceUnavailable, "Add an OpenAI API key in Settings to use voice transcription")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, (25<<20)+1024)
	if err := r.ParseMultipartForm((25 << 20) + 1024); err != nil {
		coretransport.SendErr(w, http.StatusRequestEntityTooLarge, "Audio must be smaller than 25 MB")
		return
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		coretransport.SendErr(w, http.StatusBadRequest, "Audio file is required")
		return
	}
	defer file.Close()
	if header.Size <= 0 || header.Size > (25<<20) {
		coretransport.SendErr(w, http.StatusRequestEntityTooLarge, "Audio must be between 1 byte and 25 MB")
		return
	}
	extension := strings.ToLower(filepath.Ext(header.Filename))
	contentType := map[string]string{".webm": "audio/webm", ".mp4": "audio/mp4", ".ogg": "audio/ogg"}[extension]
	if contentType == "" {
		coretransport.SendErr(w, http.StatusBadRequest, "Unsupported audio format")
		return
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {`form-data; name="file"; filename="recording` + extension + `"`},
		"Content-Type":        {contentType},
	})
	if err == nil {
		_, err = io.Copy(part, file)
	}
	if err == nil {
		err = writer.WriteField("model", "gpt-4o-mini-transcribe")
	}
	if err == nil {
		err = writer.Close()
	}
	if err != nil {
		coretransport.SendErr(w, http.StatusInternalServerError, "Could not prepare audio")
		return
	}
	request, err := http.NewRequestWithContext(r.Context(), http.MethodPost, "https://api.openai.com/v1/audio/transcriptions", &body)
	if err != nil {
		coretransport.SendErr(w, http.StatusInternalServerError, "Could not prepare transcription request")
		return
	}
	request.Header.Set("Authorization", "Bearer "+key)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	client := h.Client
	if client == nil {
		client = &http.Client{Timeout: 90 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	}
	response, err := client.Do(request)
	if err != nil {
		coretransport.SendErr(w, http.StatusBadGateway, "Transcription service is unavailable")
		return
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		coretransport.SendErr(w, http.StatusBadGateway, "Transcription failed; check the OpenAI API key and billing")
		return
	}
	var result struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&result); err != nil || strings.TrimSpace(result.Text) == "" {
		coretransport.SendErr(w, http.StatusBadGateway, "Transcription returned no text")
		return
	}
	coretransport.SendJSON(w, http.StatusOK, map[string]string{"text": result.Text})
}
