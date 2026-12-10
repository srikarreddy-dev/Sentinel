package gateway

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func newTestGateway(t *testing.T, burst, maxClients int) (*Gateway, *httptest.Server) {
	t.Helper()
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-API-Key") != "" { t.Error("gateway leaked API key upstream") }
		w.Header().Set("X-Upstream-Path", r.URL.Path)
		_, _ = io.WriteString(w, "upstream:"+r.URL.Path)
	}))
	t.Cleanup(upstream.Close)
	target, _ := url.Parse(upstream.URL)
	g, err := New(Config{Upstream: target, APIKeys: []string{"test-secret", "second-secret"},
		RequestsPerSecond: 0.01, Burst: burst, MaxClients: maxClients})
	if err != nil { t.Fatal(err) }
	return g, upstream
}

func TestHealthAndAuthentication(t *testing.T) {
	g, _ := newTestGateway(t, 5, 4)
	health := httptest.NewRecorder()
	g.ServeHTTP(health, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if health.Code != http.StatusOK { t.Fatalf("health status %d", health.Code) }
	unauthorized := httptest.NewRecorder()
	g.ServeHTTP(unauthorized, httptest.NewRequest(http.MethodGet, "/private", nil))
	if unauthorized.Code != http.StatusUnauthorized { t.Fatalf("auth status %d", unauthorized.Code) }
}

func TestProxyPreservesPathAndStripsCredential(t *testing.T) {
	g, _ := newTestGateway(t, 5, 4)
	req := httptest.NewRequest(http.MethodGet, "/v1/items?id=7", nil)
	req.Header.Set("X-API-Key", "test-secret")
	rec := httptest.NewRecorder()
	g.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK { t.Fatalf("proxy status %d: %s", rec.Code, rec.Body.String()) }
	if !strings.Contains(rec.Body.String(), "/v1/items") { t.Fatalf("unexpected body %q", rec.Body.String()) }
	if rec.Header().Get("X-Upstream-Path") != "/v1/items" { t.Fatal("path not forwarded") }
}

func TestRateLimitIsIndependentPerCredential(t *testing.T) {
	g, _ := newTestGateway(t, 1, 4)
	request := func(key string) int {
		req := httptest.NewRequest(http.MethodGet, "/limited", nil)
		req.Header.Set("X-API-Key", key)
		rec := httptest.NewRecorder()
		g.ServeHTTP(rec, req)
		return rec.Code
	}
	if got := request("test-secret"); got != http.StatusOK { t.Fatalf("first key request: %d", got) }
	if got := request("test-secret"); got != http.StatusTooManyRequests { t.Fatalf("second same-key request: %d", got) }
	if got := request("second-secret"); got != http.StatusOK { t.Fatalf("other key should have independent budget: %d", got) }
}

func TestLimiterRegistryIsBounded(t *testing.T) {
	g, _ := newTestGateway(t, 1, 1)
	if !g.allowClient("first") { t.Fatal("first client should be admitted") }
	if g.allowClient("second") { t.Fatal("new client should be rejected when registry is full") }
}

func TestInvalidConfiguration(t *testing.T) {
	if _, err := New(Config{}); err == nil { t.Fatal("expected invalid upstream error") }
	target, _ := url.Parse("https://example.com")
	if _, err := New(Config{Upstream: target, APIKeys: []string{"secret"}, RequestsPerSecond: 1, Burst: 0}); err == nil {
		t.Fatal("expected invalid burst error")
	}
	if _, err := New(Config{Upstream: target, APIKeys: []string{" "}, RequestsPerSecond: 1, Burst: 1}); err == nil {
		t.Fatal("expected blank API key error")
	}
}
