package gateway

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Config struct {
	Upstream *url.URL
	APIKey string
	RequestsPerSecond float64
	Burst int
}

type Gateway struct {
	proxy *httputil.ReverseProxy
	apiKey string
	limiter *tokenBucket
	requests atomic.Uint64
}

type tokenBucket struct {
	mu sync.Mutex
	tokens float64
	rate float64
	burst float64
	last time.Time
}

func newTokenBucket(rate float64, burst int) *tokenBucket {
	return &tokenBucket{tokens: float64(burst), rate: rate, burst: float64(burst), last: time.Now()}
}

func (b *tokenBucket) allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	elapsed := now.Sub(b.last).Seconds()
	b.last = now
	b.tokens += elapsed * b.rate
	if b.tokens > b.burst { b.tokens = b.burst }
	if b.tokens < 1 { return false }
	b.tokens--
	return true
}

func New(config Config) (*Gateway, error) {
	if config.Upstream == nil || (config.Upstream.Scheme != "http" && config.Upstream.Scheme != "https") || config.Upstream.Host == "" {
		return nil, errors.New("upstream must be an absolute HTTP(S) URL")
	}
	if strings.TrimSpace(config.APIKey) == "" { return nil, errors.New("API key must be configured") }
	if config.RequestsPerSecond <= 0 || config.Burst < 1 { return nil, errors.New("rate and burst must be positive") }
	proxy := httputil.NewSingleHostReverseProxy(config.Upstream)
	originalDirector := proxy.Director
	proxy.Director = func(r *http.Request) {
		originalDirector(r)
		r.Header.Del("X-API-Key")
	}
	return &Gateway{proxy: proxy, apiKey: config.APIKey, limiter: newTokenBucket(config.RequestsPerSecond, config.Burst)}, nil
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/healthz" && r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status":"ok"})
		return
	}
	provided := r.Header.Get("X-API-Key")
	if len(provided) != len(g.apiKey) || subtle.ConstantTimeCompare([]byte(provided), []byte(g.apiKey)) != 1 {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if !g.limiter.allow() {
		w.Header().Set("Retry-After", "1")
		http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
		return
	}
	id := strconv.FormatUint(g.requests.Add(1), 10)
	r.Header.Set("X-Gateway-Request-ID", id)
	g.proxy.ServeHTTP(w, r)
}

func ClientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil { return r.RemoteAddr }
	return host
}
