package tests

import (
	"bytes"
	coreaccess "github.com/futrx-com/remote.futrx.com/internal/core/access"
	coretransport "github.com/futrx-com/remote.futrx.com/internal/core/transport"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/service/auth"
	"github.com/futrx-com/remote.futrx.com/internal/modules/harness/transport"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOdooVoice(t *testing.T) {
	mux := http.NewServeMux()
	h := transport.VoiceRoutes{Store: auth.OpenCredentials(t.TempDir()), Client: &http.Client{Transport: odooTestTransport(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("Authorization") != "Bearer server-secret" || r.FormValue("model") != "gpt-4o-mini-transcribe" {
			t.Fatal("incorrect request")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"text":"hello"}`))}, nil
	})}}
	h.RegisterRoutes(mux)
	for _, isAdmin := range []bool{false, true} {
		req := httptest.NewRequest("PUT", "/api/admin/voice/api-key", strings.NewReader(`{"apiKey":"server-secret"}`))
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req.WithContext(coretransport.WithCaller(t.Context(), coreaccess.Caller{IsAdmin: isAdmin, Email: "demo@example.test"})))
		if (!isAdmin && w.Code != 403) || (isAdmin && w.Code != 200) || strings.Contains(w.Body.String(), "server-secret") {
			t.Fatal(w.Code)
		}
	}
	var data bytes.Buffer
	writer := multipart.NewWriter(&data)
	file, _ := writer.CreateFormFile("file", "voice.webm")
	io.WriteString(file, "test")
	writer.Close()
	req := httptest.NewRequest("POST", "/api/voice/transcription", &data)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req.WithContext(coretransport.WithCaller(t.Context(), coreaccess.Caller{Email: "demo@example.test"})))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "hello") {
		t.Fatal(w.Code, w.Body.String())
	}
}
