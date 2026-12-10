# Sentinel

[Product guide and edition roadmap](docs/product-guide.md) — usage, limits and planned commercial tiers.

**An educational HTTP API gateway in Go.**  
**Version:** 1.0.0-rc.1 · **Status:** Release candidate; not production-certified ingress infrastructure.

Sentinel combines API-key authentication, per-key token buckets, circuit breakers, static upstream pools, request metrics and privacy-conscious access logs.

## Capabilities

- Multiple API keys with constant-time value comparison.
- Bounded per-credential token buckets and limiter registry.
- Static HTTP(S) upstream pool with round-robin routing and independent circuit breakers.
- Payload-free JSON access logs and process-local request metrics.
- Configurable request-body cap; oversized known-length and chunked bodies are rejected before proxying.
- Loopback-only CLI binding and explicit server timeouts.

## Quick start

Requires Go 1.22+.

\`\`\`bash
export SENTINEL_UPSTREAM=http://127.0.0.1:9000
export SENTINEL_API_KEYS=replace-with-a-long-random-key
export SENTINEL_RPS=20
export SENTINEL_BURST=40
go run ./cmd/sentinel
\`\`\`

For a static upstream pool, set SENTINEL_UPSTREAMS to a comma-separated list of HTTP(S) URLs instead of SENTINEL_UPSTREAM. Send X-API-Key to proxied routes. GET /healthz is unauthenticated.

## Verification

\`\`\`bash
go test -race -cover ./...
go vet ./...
go test -run '^$' -bench BenchmarkHealthMetrics -benchtime=1000x ./gateway
\`\`\`

## Security boundaries

The CLI binds to 127.0.0.1 by default. Metrics are process-local; access logs omit paths, headers, bodies, credentials and remote addresses. Request bodies are buffered up to the configured limit. Streaming and WebSocket proxying are not supported by the current response wrapper. The upstream pool is static; there is no health-based failover, retry policy, distributed quota, TLS termination, key-rotation API or production security certification. Do not expose this educational service directly to the public internet.

See [v0.9 implementation notes](docs/v0.9.md) and the [v1.0 release gate](docs/v1.0-release-checklist.md).

## License status

No LICENSE file or SPDX license is currently declared. Do not assume reuse or redistribution rights until the maintainer chooses and records a license.
