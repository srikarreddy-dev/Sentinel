# Sentinel — product guide and edition specification

**Public engineering preview; no paid edition is available.** Product focus: Offline API gateway policy review. Existing core and merged preview are implemented; other tier descriptions are proposed requirements. Public visibility does not grant a license.

## Setup and first workflow

Go 1.22+. Run `go test -race -cover ./...` and `go vet ./...`; follow the README loopback demo.

Use `gateway.InspectConfig(config)` with the same Config used by gateway.New. Findings contain stable codes, not secrets or upstream addresses. An invalid configuration produces invalid_config; other checks cover plaintext upstreams, short keys and client capacity below the key count. Empty findings do not establish production safety.

## Verification and troubleshooting

- Run README verification commands on the checked-out revision, where permitted.
- [Post-merge CI evidence](https://github.com/srikarreddy-dev/Sentinel/actions/runs/48640321676) is historical, not a warranty.
- Use synthetic inputs. Report revision, environment, configuration and sanitized errors; never submit secrets.
- Do not infer safety or correctness from a missing finding or failed report.

## Edition specification

| Edition | Scope | Release requirement |
|---|---|---|
| Community | Existing documented core | Publicly viewable; reuse rights not established |
| Pro | Offline gateway configuration inspection and CLI; versioned configuration baselines and stricter reports | Preview implemented; remaining features require documented API, positive and negative tests, clean-install verification and versioned outputs |
| Team | Scoped operator access, shared configuration review and change approvals | Planned; demonstrate scope isolation, authorized collaboration, configuration history and conflict handling |
| Enterprise | Authenticated transport, key rotation, durable audit, independent security testing and deployment controls | Planned; threat model, least privilege, recovery/retention tests, independent review and support terms |
| Commercial/OEM | Support, integration and separately negotiated add-ons | Not offered; ownership, dependency and written agreement review required |

## Security and operational boundaries

Loopback-only educational proxy; no TLS termination, distributed quotas, streaming or production certification. No service-level agreement, hosted service or compliance certification is promised.

## Licensing and distribution

No LICENSE file is currently present and the README does not declare reuse rights. Public visibility is not permission to copy, redistribute or commercialize the source. Before distributing any edition, the maintainer must verify ownership, dependency obligations and any contributor rights and choose and publish appropriate terms. The planned model is a permissively licensed core where authorized, paid support or services and separately developed add-ons under reviewed terms. This guide grants no additional rights, and sets no pricing or entitlement system.

## Release checklist

- [ ] Resolve and publish approved license and notices before distribution.
- [ ] Complete remaining Pro functionality with end-to-end tests.
- [ ] Complete Team and Enterprise isolation, governance and audit controls.
- [ ] Publish versioned artifacts, user/administrator guides and upgrade/rollback notes.
- [ ] Independently review release and document support/security contact arrangements.

## Offline configuration CLI preview

With the existing SENTINEL_UPSTREAM(S), SENTINEL_API_KEYS, SENTINEL_RPS and SENTINEL_BURST environment variables set, run `go run ./cmd/sentinel --check-config`. The CLI emits JSON with stable finding codes and passed status, without starting a listener or contacting upstreams. The built binary exits 0 on no findings, 3 on policy findings, 2 on invalid validated configuration or arguments; environment parsing errors exit 1. Go run may wrap a nonzero program exit. A pass is not a security approval.

## Versioned review policy (local collaboration preview)

Use `gateway.ReviewConfig(config, gateway.ReviewPolicy{SchemaVersion:1, Revision:2, RequireHTTPS:true, MinKeyLength:32})`. It returns a local typed policy with redacted findings; invalid base configuration cannot pass. HTTPS/key length choices are advisory and do not alter gateway runtime behavior. A relaxed profile is not a security recommendation. No upstream requests, secret export, or hosted policy distribution.

## Audit evidence preview

`ConfigEvidence(config, policy)` hashes the redacted review (policy, finding codes and pass result), not secret keys or endpoint addresses. Configurations with equivalent findings can share a digest. It is not a configuration fingerprint or security approval. Retain the digest independently; no signatures or durable audit store.

## Release source inventory

Run `python3 tools/release_inventory.py > /tmp/source-inventory.json` from a clean repository root and `python3 tools/release_inventory.py --verify /tmp/source-inventory.json` against the same revision. CI tests the inventory tool and archives a bounded, deterministic manifest of tracked regular files, Git blob IDs and SHA-256 hashes of checkout bytes. Dirty tracked files and unsupported file types fail closed; untracked files are intentionally excluded. This requires a trusted checkout with no concurrent writer, and line-ending conversion can change hashes. It is a source inventory, not a dependency SBOM, signed provenance, reproducible binary build or security certification. Retain the manifest independently.
