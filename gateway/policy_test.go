package gateway

import (
    "net/url"
    "testing"
)

func TestInspectConfig(t *testing.T) {
    target, _ := url.Parse("http://localhost:9000")
    config := Config{Upstream: target, APIKeys: []string{"short"}, RequestsPerSecond: 1, Burst: 1}
    got := InspectConfig(config)
    if len(got) != 2 || got[0].Code != "plaintext_upstream" || got[1].Code != "short_api_key" {
        t.Fatalf("unexpected findings: %+v", got)
    }
    config.APIKeys = nil
    got = InspectConfig(config)
    if len(got) != 1 || got[0].Code != "invalid_config" {
        t.Fatalf("invalid config not detected: %+v", got)
    }
}
