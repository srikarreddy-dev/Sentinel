# Sentinel

## v0.9.0 development preview

Static upstream pools via SENTINEL_UPSTREAMS, request metrics, payload-free JSON access logs, safer config validation and loopback-only launcher. See [milestones and limits](docs/v0.9.md). AI-assisted educational implementation.

## v0.4.0 milestone

Config.Upstreams accepts a static pool of HTTP(S) targets, each with an independent circuit breaker. Authenticated requests round-robin without retrying writes or bypassing open circuits. Existing CLI remains single-upstream.

## v0.3.0 milestone

Circuit breaker trips after consecutive upstream transport errors or HTTP 5xx, then permits one half-open probe after cooldown. A single local breaker per upstream, not a distributed availability guarantee.

An educational HTTP API gateway in Go: multi-key authentication, bounded per-credential token buckets, health checks and reverse proxying.

## Run

    export SENTINEL_UPSTREAM=http://localhost:9000
    export SENTINEL_API_KEYS=replace-this,with-two-long-random-keys
    go run ./cmd/sentinel

Send X-API-Key to access proxied routes. GET /healthz is unauthenticated. The per-key rate budget is configured in code; the in-memory limiter registry has a hard maximum.

## v0.2.0

- Multiple configured API credentials with constant-time comparison.
- Independent token bucket per credential.
- Bounded limiter registry; excess new identities fail closed.
- X-API-Key is removed before forwarding.
- Go race tests and vet.

The limiter is in-memory and per credential, not per end-user or distributed. The CLI currently accepts one SENTINEL_API_KEY in v0.1; update the launcher to supply APIKeys for multi-key operation. There is no key rotation endpoint, TLS termination, circuit breaker, distributed quota, audit persistence or production security certification.
