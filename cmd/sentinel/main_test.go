package main

import (
    "bytes"
    "net/url"
    "strings"
    "testing"
    "github.com/srikarreddy-dev/Sentinel/gateway"
)

func TestOfflineConfigCheck(t *testing.T) {
    target, _ := url.Parse("http://localhost:9000")
    config := gateway.Config{Upstream:target, APIKeys:[]string{"secret-synthetic"}, RequestsPerSecond:1, Burst:1}
    var out bytes.Buffer
    if code:=checkConfig(config,&out);code!=3 {t.Fatalf("unexpected exit: %d",code)}
    if strings.Contains(out.String(),"secret-synthetic")||strings.Contains(out.String(),"localhost") {t.Fatal("secret or address exposed")}
    config.APIKeys=nil
    if code:=checkConfig(config,&out);code!=2 {t.Fatalf("invalid config exit: %d",code)}
    config.APIKeys=[]string{strings.Repeat("x",32)}
    target.Scheme="https"
    if code:=checkConfig(config,&out);code!=0 {t.Fatalf("valid config exit: %d",code)}
}
