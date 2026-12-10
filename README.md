# Sentinel

An educational HTTP API gateway in Go: API-key authentication, a bounded global token bucket, health checks and reverse proxying.

## Run

    export SENTINEL_UPSTREAM=http://localhost:9000
    export SENTINEL_API_KEY=replace-with-a-long-random-secret
    go run ./cmd/sentinel

Send X-API-Key to access proxied routes. GET /healthz is unauthenticated. Configure SENTINEL_RPS and SENTINEL_BURST to change the global rate budget.

## v0.1.0 scope

- Validates an absolute HTTP(S) upstream.
- Constant-time comparison for the configured single API key.
- Bounded global token bucket; rejected requests receive 429 and Retry-After.
- Strips X-API-Key before forwarding.
- Read-header and idle timeouts on the server.
- Race-detector tests and Go vet.

This is a learning gateway, not an internet-ready security boundary. The limiter is global and in-memory, API key rotation/multiple identities are absent, health checks do not verify upstream health, forwarded proxy headers are not trusted for identity, and there is no TLS termination, distributed quota, circuit breaker or audit persistence. Put it behind a properly configured TLS ingress and do not expose the sample key.
