package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHTTPRoutes(t *testing.T) {
	handler := NewHandler()
	for _, tc := range []struct {
		method, path                string
		code                        int
		contentType, body, location string
	}{
		{"HEAD", "/", 404, "text/plain", "404 page not found", ""},
		{"GET", "/missing", 404, "text/plain", "404 page not found", ""},
		{"POST", "/api/", 404, "text/plain", "404 page not found", ""},
		{"HEAD", "/api/", 404, "text/plain", "404 page not found", ""},
		{"GET", "/api?username=somebody", 301, "text/html; charset=utf-8", "", "/api/?username=somebody"},
		{"GET", "/api/top-langs/?a=1", 301, "text/html; charset=utf-8", "", "/api/top-langs?a=1"},
		{"GET", "/api//", 301, "text/html; charset=utf-8", "", "/api/"},
		{"GET", "/api/?locale=invalid-language", 400, "image/svg+xml", "<svg", ""},
		{"GET", "/api/pin?locale=invalid-language", 400, "image/svg+xml", "<svg", ""},
		{"GET", "/api/top-langs?locale=invalid-language", 400, "image/svg+xml", "<svg", ""},
		{"GET", "/api/gist", 200, "image/svg+xml", "<svg", ""},
		{"GET", "/api/wakatime", 200, "image/svg+xml", "<svg", ""},
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			handler.ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != tc.code || w.Header().Get("Content-Type") != tc.contentType || w.Header().Get("Location") != tc.location || !strings.Contains(w.Body.String(), tc.body) {
				t.Fatalf("status=%d, headers=%v, body=%q", w.Code, w.Header(), w.Body.String())
			}
		})
	}
}

func TestForwardedRedirect(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest("GET", "/api?x=y", nil)
	r.Header.Set("X-Forwarded-Prefix", "/public")
	NewHandler().ServeHTTP(w, r)
	if got := w.Header().Get("Location"); got != "/public/api/?x=y" {
		t.Errorf("Location = %q", got)
	}
}

// Stub GitHub at the HTTP transport boundary so the full rendering path runs offline.
type graphQLFixture string

func (data graphQLFixture) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.Body != nil {
		req.Body.Close()
	}
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(string(data)))}, nil
}

func TestRenderCard(t *testing.T) {
	t.Setenv("PAT_1", "fixture")
	t.Setenv("NODE_ENV", "test")
	t.Setenv("CACHE_SECONDS", "3600")
	prev := http.DefaultTransport
	http.DefaultTransport = graphQLFixture(`{"data":{"viewer":{"gist":{"description":"fixture","owner":{"login":"demo"},"files":[{"name":"main.go","language":{"name":"Go"},"size":100}]}}}}`)
	t.Cleanup(func() { http.DefaultTransport = prev })
	w := httptest.NewRecorder()
	NewHandler().ServeHTTP(w, httptest.NewRequest("GET", "/api/gist?id=fixture&cache_seconds=3600", nil))
	if w.Code != http.StatusOK || w.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(w.Header().Get("Cache-Control"), "max-age=") || !strings.Contains(w.Body.String(), "<svg") || !strings.Contains(w.Body.String(), "fixture") {
		t.Fatalf("status=%d headers=%v body=%.250s", w.Code, w.Header(), w.Body.String())
	}
}
