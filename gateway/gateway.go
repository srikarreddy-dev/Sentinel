package gateway

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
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
	APIKeys []string
	RequestsPerSecond float64
	Burst int
	MaxClients int
}

type Gateway struct {
	proxy *httputil.ReverseProxy
	apiKeys []string
	rate float64
	burst int
	maxClients int
	limitMu sync.Mutex
	limiters map[string]*tokenBucket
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
	b.tokens += now.Sub(b.last).Seconds() * b.rate
	b.last = now
	if b.tokens > b.burst { b.tokens = b.burst }
	if b.tokens < 1 { return false }
	b.tokens--
	return true
}

func New(config Config) (*Gateway, error) {
	if config.Upstream == nil || (config.Upstream.Scheme != "http" && config.Upstream.Scheme != "https") || config.Upstream.Host == "" {
		return nil, errors.New("upstream must be an absolute HTTP(S) URL")
	}
	if len(config.APIKeys) == 0 { return nil, errors.New("at least one API key must be configured") }
	keys := append([]string(nil), config.APIKeys...)
	for _, key := range keys {
		if strings.TrimSpace(key) == "" { return nil, errors.New("API keys cannot be blank") }
	}
	if config.RequestsPerSecond <= 0 || config.Burst < 1 { return nil, errors.New("rate and burst must be positive") }
	if config.MaxClients < 1 { config.MaxClients = 1024 }
	proxy := httputil.NewSingleHostReverseProxy(config.Upstream)
	breaker, _ := NewBreaker(http.DefaultTransport, 3, 10*time.Second)
	proxy.Transport = breaker
	originalDirector := proxy.Director
	proxy.Director = func(r *http.Request) {
		originalDirector(r)
		r.Header.Del("X-API-Key")
	}
	return &Gateway{
		proxy: proxy, apiKeys: keys, rate: config.RequestsPerSecond, burst: config.Burst,
		maxClients: config.MaxClients, limiters: make(map[string]*tokenBucket),
	}, nil
}

func (g *Gateway) authenticate(provided string) (string, bool) {
	for i, key := range g.apiKeys {
		if len(provided) == len(key) && subtle.ConstantTimeCompare([]byte(provided), []byte(key)) == 1 {
			return strconv.Itoa(i), true
		}
	}
	return "", false
}

func (g *Gateway) allowClient(keyID string) bool {
	g.limitMu.Lock()
	limiter := g.limiters[keyID]
	if limiter == nil {
		if len(g.limiters) >= g.maxClients {
			g.limitMu.Unlock()
			return false
		}
		limiter = newTokenBucket(g.rate, g.burst)
		g.limiters[keyID] = limiter
	}
	g.limitMu.Unlock()
	return limiter.allow()
}

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/healthz" && r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{"status":"ok"})
		return
	}
	keyID, ok := g.authenticate(r.Header.Get("X-API-Key"))
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}
	if !g.allowClient(keyID) {
		w.Header().Set("Retry-After", "1")
		http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
		return
	}
	r.Header.Set("X-Gateway-Request-ID", strconv.FormatUint(g.requests.Add(1), 10))
	g.proxy.ServeHTTP(w, r)
}
