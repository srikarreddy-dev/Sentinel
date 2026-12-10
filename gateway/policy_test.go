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


func TestVersionedReview(t *testing.T) {
    target, _ := url.Parse("http://localhost:9000")
    config := Config{Upstream:target, APIKeys:[]string{"short"}, RequestsPerSecond:1, Burst:1}
    policy := ReviewPolicy{SchemaVersion:1, Revision:2, RequireHTTPS:true, MinKeyLength:32}
    report, err := ReviewConfig(config, policy)
    if err != nil || report.Passed || len(report.Findings)!=2 {t.Fatal(report,err)}
    policy.RequireHTTPS=false
    policy.MinKeyLength=5
    report,err=ReviewConfig(config,policy)
    if err!=nil||!report.Passed {t.Fatal(report,err)}
    config.APIKeys=nil
    report,err=ReviewConfig(config,policy)
    if err!=nil||report.Passed||report.Findings[0].Code!="invalid_config" {t.Fatal(report,err)}
    policy.Revision=0
    if _,err:=ReviewConfig(config,policy);err==nil {t.Fatal("bad revision accepted")}
}

func TestConfigEvidence(t *testing.T) {
    target,_:=url.Parse("http://localhost:9000")
    config:=Config{Upstream:target,APIKeys:[]string{"secret"},RequestsPerSecond:1,Burst:1}
    policy:=ReviewPolicy{SchemaVersion:1,Revision:2,RequireHTTPS:true,MinKeyLength:32}
    review,digest,err:=ConfigEvidence(config,policy)
    if err!=nil||review.Passed||len(digest)!=64 {t.Fatal(review,digest,err)}
    config.APIKeys=[]string{"another"}
    _,same,err:=ConfigEvidence(config,policy)
    if err!=nil||same!=digest {t.Fatal(same,err)}
    policy.Revision=3
    _,changed,err:=ConfigEvidence(config,policy)
    if err!=nil||changed==digest {t.Fatal(changed,err)}
}
