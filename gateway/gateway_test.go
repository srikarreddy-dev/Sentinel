package gateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func newTestGateway(t *testing.T, burst int) (*Gateway, *httptest.Server) {
	t.Helper()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "" { t.Error("gateway leaked API key upstream") }
		w.Header().Set("X-Upstream-Path", r.URL.Path)
		_, _ = io.WriteString(w, "upstream:"+r.URL.Path)
	}))
	t.Cleanup(upstream.Close)
	target, _ := url.Parse(upstream.URL)
	g, err := New(Config{Upstream: target, APIKey: "test-secret", RequestsPerSecond: 0.01, Burst: burst})
	if err != nil { t.Fatal(err) }
	return g, upstream
}

func TestHealthAndAuthentication(t *testing.T) {
	g, _ := newTestGateway(t, 5)
	health := httptest.NewRecorder()
	g.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Code != http.StatusOK { t.Fatalf("health status %d", health.Code) }
	unauthorized := httptest.NewRecorder()
	g.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/private", nil))
	if unauthorized.Code != http.StatusUnauthorized { t.Fatalf("auth status %d", unauthorized.Code) }
}

func TestProxyPreservesPathAndStripsCredential(t *testing.T) {
	g, _ := newTestGateway(t, 5)
	req := httptest.NewRequest(http.MethodGet, "/v1/items?id=7", nil)
	req.Header.Set("X-API-Key", "test-secret")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK { t.Fatalf("proxy status %d: %s", rec.Code, rec.Body.String()) }
	if !strings.Contains(rec.Body.String(), "/v1/items") { t.Fatalf("unexpected body %q", rec.Body.String()) }
	if rec.Header().Get("X-Upstream-Path") != "/v1/items" { t.Fatal("path not forwarded") }
}

func TestGlobalTokenBucketRateLimit(t *testing.T) {
	g, _ := newTestGateway(t, 1)
	for i := 0; i < 2; i++ {
		req := httptest.NewRequest(http.MethodGet, "/limited", nil)
		req.Header.Set("X-API-Key", "test-secret")
		rec := httptest.NewRecorder()
		g.ServeHTTP(rec, req)
		if i == 0 && rec.Code != http.StatusOK { t.Fatalf("first request status %d", rec.Code) }
		if i == 1 && rec.Code != http.StatusTooManyRequests { t.Fatalf("second request status %d", rec.Code) }
	}
}

func TestInvalidConfiguration(t *testing.T) {
	if _, err := New(Config{}); err == nil { t.Fatal("expected invalid upstream error") }
	target, _ := url.Parse("https://example.com")
	if _, err := New(Config{Upstream: target, APIKey: "secret", RequestsPerSecond: 1, Burst: 0}); err == nil {
		t.Fatal("expected invalid burst error")
	}
}
