package gateway

import (
    "bytes"
    "crypto/subtle"
    "encoding/json"
    "errors"
    "io"
    "math"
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
    Upstreams []*url.URL
    APIKeys []string
    RequestsPerSecond float64
    Burst int
    MaxClients int
    AccessLog io.Writer
    MaxBodyBytes int64
}

type Gateway struct {
    proxies []*httputil.ReverseProxy
    next atomic.Uint64
    apiKeys []string
    rate float64
    burst int
    maxClients int
    limitMu sync.Mutex
    limiters map[string]*tokenBucket
    requests atomic.Uint64
    observation observer
    maxBody int64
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
    targets := config.Upstreams
    if len(targets) == 0 { targets = []*url.URL{config.Upstream} }
    if len(targets) > 64 { return nil, errors.New("too many upstreams") }
    for _, target := range targets {
        if target == nil || (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" || target.User != nil || target.Fragment != "" {
            return nil, errors.New("invalid upstream URL")
        }
    }
    if len(config.APIKeys) == 0 { return nil, errors.New("at least one API key must be configured") }
    keys := append([]string(nil), config.APIKeys...)
    seen := map[string]bool{}
    for _, key := range keys {
        if strings.TrimSpace(key) == "" || seen[key] { return nil, errors.New("API keys must be unique and nonblank") }
        seen[key] = true
    }
    if math.IsNaN(config.RequestsPerSecond) || math.IsInf(config.RequestsPerSecond, 0) || config.RequestsPerSecond <= 0 || config.Burst < 1 {
        return nil, errors.New("rate and burst must be positive")
    }
    if config.MaxClients < 1 { config.MaxClients = 1024 }
    if config.MaxBodyBytes < 0 || config.MaxBodyBytes > 64*1024*1024 { return nil, errors.New("invalid body limit") }
    if config.MaxBodyBytes == 0 { config.MaxBodyBytes = 1024*1024 }
    proxies := make([]*httputil.ReverseProxy, 0, len(targets))
    for _, target := range targets {
        copied := *target
        proxy := httputil.NewSingleHostReverseProxy(&copied)
        breaker, _ := NewBreaker(http.DefaultTransport, 3, 10*time.Second)
        proxy.Transport = breaker
        originalDirector := proxy.Director
        proxy.Director = func(r *http.Request) {
            originalDirector(r)
            r.Header.Del("X-API-Key")
            r.Header.Del("X-Forwarded-For")
            r.Header.Del("X-Forwarded-Host")
            r.Header.Del("X-Forwarded-Proto")
            r.Header.Del("Forwarded")
        }
        proxies = append(proxies, proxy)
    }
    return &Gateway{
        proxies: proxies, apiKeys: keys, observation: observer{writer: config.AccessLog},
        maxBody: config.MaxBodyBytes, rate: config.RequestsPerSecond, burst: config.Burst,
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

func (g *Gateway) Metrics() Metrics { return g.observation.snapshot() }

func (g *Gateway) ServeHTTP(w http.ResponseWriter, r *http.Request) {
    g.observation.wrap(w, r, g.serve)
}

func (g *Gateway) serve(w http.ResponseWriter, r *http.Request) {
    if r.URL.Path == "/healthz" && r.Method == http.MethodGet {
        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
        return
    }
    keyID, ok := g.authenticate(r.Header.Get("X-API-Key"))
    if !ok {
        http.Error(w, "unauthorized", http.StatusUnauthorized)
        return
    }
    if r.ContentLength > g.maxBody {
        http.Error(w, "request too large", http.StatusRequestEntityTooLarge)
        return
    }
    if !g.allowClient(keyID) {
        w.Header().Set("Retry-After", "1")
        http.Error(w, "rate limit exceeded", http.StatusTooManyRequests)
        return
    }
    if r.Body != nil {
        body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, g.maxBody))
        _ = r.Body.Close()
        if err != nil {
            var maxErr *http.MaxBytesError
            if errors.As(err, &maxErr) {
                http.Error(w, "request too large", http.StatusRequestEntityTooLarge)
            } else {
                http.Error(w, "invalid request body", http.StatusBadRequest)
            }
            return
        }
        r.Body = io.NopCloser(bytes.NewReader(body))
        r.ContentLength = int64(len(body))
        r.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(body)), nil }
    }
    r.Header.Set("X-Gateway-Request-ID", strconv.FormatUint(g.requests.Add(1), 10))
    g.proxies[(g.next.Add(1)-1)%uint64(len(g.proxies))].ServeHTTP(w, r)
}
