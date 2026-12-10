# Changelog

## 1.0.0-rc.1

- Consolidated the v0.5–v0.9 gateway, metrics, logging and hardening work.
- Corrected the documented multi-key and multi-upstream CLI configuration.
- Buffered and bounded request bodies so chunked over-limit requests receive 413 before proxying.
- Added a regression test for chunked request-body limits.
- Documented loopback, logging, streaming and licensing boundaries.

## 0.9.0

- Added request metrics, payload-free access logs, configuration hardening and static upstream pools.
