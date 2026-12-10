package gateway

import (
    "bytes"
    "encoding/json"
    "math"
    "net/http"
    "net/http/httptest"
    "net/url"
    "strings"
    "sync/atomic"
    "testing"
)

func TestMetricsAndPrivateLogs(t *testing.T) {
    var buf bytes.Buffer
    upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        if r.Header.Get("X-Forwarded-For") == "spoof" { t.Error("spoof forwarded") }
        w.WriteHeader(201)
    }))
    defer upstream.Close()
    u, _ := url.Parse(upstream.URL)
    g, err := New(Config{Upstream: u, APIKeys: []string{"secret-test"}, RequestsPerSecond: 1, Burst: 1, AccessLog: &buf, MaxBodyBytes: 8})
    if err != nil { t.Fatal(err) }
    for _, item := range []struct{ key, body string; want int }{{"", "", 401}, {"secret-test", "123456789", 413}, {"secret-test", "", 201}, {"secret-test", "", 429}} {
        r := httptest.NewRequest("POST", "/private?secret=query-secret", strings.NewReader(item.body))
        r.Header.Set("X-API-Key", item.key)
        r.Header.Set("X-Forwarded-For", "spoof")
        w := httptest.NewRecorder()
        g.ServeHTTP(w, r)
        if w.Code != item.want { t.Fatal(w.Code, item.want) }
    }
    s := g.Metrics()
    if s.Total != 4 || s.InFlight != 0 || s.Responses2xx != 1 || s.Responses4xx != 3 { t.Fatal(s) }
    if strings.Contains(buf.String(), "secret") || strings.Contains(buf.String(), "private") { t.Fatal("leaked") }
    dec := json.NewDecoder(&buf)
    for i := 0; i < 4; i++ {
        var row map[string]any
        if err = dec.Decode(&row); err != nil || len(row) != 2 { t.Fatal(row, err) }
    }
    if _, err := New(Config{Upstream: u, APIKeys: []string{"x"}, RequestsPerSecond: math.NaN(), Burst: 1}); err == nil { t.Fatal("accepted NaN") }
}

func TestChunkedBodyLimit(t *testing.T) {
    var called atomic.Bool
    upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        called.Store(true)
        w.WriteHeader(http.StatusOK)
    }))
    defer upstream.Close()
    u, _ := url.Parse(upstream.URL)
    g, err := New(Config{Upstream: u, APIKeys: []string{"secret-test"}, RequestsPerSecond: 10, Burst: 10, MaxBodyBytes: 8})
    if err != nil { t.Fatal(err) }
    r := httptest.NewRequest("POST", "/upload", strings.NewReader("123456789"))
    r.ContentLength = -1
    r.TransferEncoding = []string{"chunked"}
    r.Header.Set("X-API-Key", "secret-test")
    w := httptest.NewRecorder()
    g.ServeHTTP(w, r)
    if w.Code != http.StatusRequestEntityTooLarge || called.Load() { t.Fatalf("status=%d upstream_called=%v", w.Code, called.Load()) }
}

func BenchmarkHealthMetrics(b *testing.B) {
    u, _ := url.Parse("http://127.0.0.1:1")
    g, _ := New(Config{Upstream: u, APIKeys: []string{"test"}, RequestsPerSecond: 1, Burst: 1})
    r := httptest.NewRequest("GET", "/healthz", nil)
    b.ResetTimer()
    for i := 0; i < b.N; i++ { g.ServeHTTP(httptest.NewRecorder(), r) }
}
