package gateway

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
