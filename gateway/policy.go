package gateway

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "errors"
)

// PolicyFinding contains a stable code, never a secret or upstream URL.
type PolicyFinding struct {
    Code string
}

// InspectConfig performs local checks without network requests. It does not
// establish that an upstream is trusted, reachable or production ready.
func InspectConfig(config Config) []PolicyFinding {
    findings := []PolicyFinding{}
    if _, err := New(config); err != nil {
        return []PolicyFinding{{Code: "invalid_config"}}
    }
    targets := config.Upstreams
    if len(targets) == 0 {
        targets = append(targets, config.Upstream)
    }
    for _, target := range targets {
        if target.Scheme != "https" {
            findings = append(findings, PolicyFinding{Code: "plaintext_upstream"})
            break
        }
    }
    for _, key := range config.APIKeys {
        if len(key) < 32 {
            findings = append(findings, PolicyFinding{Code: "short_api_key"})
            break
        }
    }
    if config.MaxClients > 0 && config.MaxClients < len(config.APIKeys) {
        findings = append(findings, PolicyFinding{Code: "client_capacity_below_key_count"})
    }
    return findings
}


// ReviewPolicy is a local advisory policy, not an authentication boundary.
type ReviewPolicy struct {
    SchemaVersion int
    Revision int
    RequireHTTPS bool
    MinKeyLength int
}

type PolicyReview struct {
    Policy ReviewPolicy
    Findings []PolicyFinding
    Passed bool
}

func ReviewConfig(config Config, policy ReviewPolicy) (PolicyReview, error) {
    if policy.SchemaVersion != 1 || policy.Revision < 1 ||
        policy.MinKeyLength < 1 || policy.MinKeyLength > 4096 {
        return PolicyReview{}, errors.New("invalid review policy")
    }
    result := PolicyReview{Policy: policy, Findings: []PolicyFinding{}}
    base := InspectConfig(config)
    for _, f := range base {
        // Preserve structural/capacity findings. Profile sets HTTPS and key-length requirements.
        if f.Code != "plaintext_upstream" && f.Code != "short_api_key" {
            result.Findings = append(result.Findings, f)
        }
    }
    if len(base) > 0 && base[0].Code == "invalid_config" { return result, nil }
    targets := config.Upstreams
    if len(targets) == 0 { targets = append(targets, config.Upstream) }
    if policy.RequireHTTPS {
        for _, target := range targets {
            if target.Scheme != "https" {
                result.Findings = append(result.Findings, PolicyFinding{Code:"plaintext_upstream"})
                break
            }
        }
    }
    for _, key := range config.APIKeys {
        if len(key) < policy.MinKeyLength {
            result.Findings = append(result.Findings, PolicyFinding{Code:"short_api_key"})
            break
        }
    }
    result.Passed = len(result.Findings) == 0
    return result, nil
}

// ConfigEvidence fingerprints the redacted review using Go JSON struct encoding.
func ConfigEvidence(config Config, policy ReviewPolicy) (PolicyReview, string, error) {
    review, err := ReviewConfig(config, policy)
    if err != nil { return PolicyReview{}, "", err }
    raw, err := json.Marshal(review)
    if err != nil { return PolicyReview{}, "", err }
    digest := sha256.Sum256(raw)
    return review, hex.EncodeToString(digest[:]), nil
}
