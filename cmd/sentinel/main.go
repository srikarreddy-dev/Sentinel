package main
import("encoding/json";"io";"log";"net/http";"net/url";"os";"strconv";"strings";"time";"github.com/srikarreddy-dev/Sentinel/gateway")
// checkConfig performs no network I/O and returns only redacted diagnostic codes.
func checkConfig(config gateway.Config, out io.Writer) int {
    findings := gateway.InspectConfig(config)
    report := struct {
        SchemaVersion int `json:"schema_version"`
        Findings []gateway.PolicyFinding `json:"findings"`
        Passed bool `json:"passed"`
    }{1, findings, len(findings)==0}
    if err := json.NewEncoder(out).Encode(report); err != nil { return 2 }
    if len(findings)==0 { return 0 }
    if findings[0].Code=="invalid_config" { return 2 }
    return 3
}

func main(){
 check:=len(os.Args)==2&&os.Args[1]=="--check-config"
 if len(os.Args)>1&&!check{log.Print("usage: sentinel [--check-config]");os.Exit(2)}
 raw:=os.Getenv("SENTINEL_UPSTREAMS");if raw==""{raw=os.Getenv("SENTINEL_UPSTREAM")}
 var targets []*url.URL
 for _,s:=range strings.Split(raw,","){u,err:=url.Parse(strings.TrimSpace(s));if err!=nil{log.Fatal("invalid upstream")};targets=append(targets,u)}
 rate,burst:=20.0,40
 var err error
 if s:=os.Getenv("SENTINEL_RPS");s!=""{rate,err=strconv.ParseFloat(s,64);if err!=nil{log.Fatal("invalid rate")}}
 if s:=os.Getenv("SENTINEL_BURST");s!=""{burst,err=strconv.Atoi(s);if err!=nil{log.Fatal("invalid burst")}}
 config:=gateway.Config{Upstreams:targets,APIKeys:strings.Split(os.Getenv("SENTINEL_API_KEYS"),","),RequestsPerSecond:rate,Burst:burst,AccessLog:os.Stdout}
 if check{os.Exit(checkConfig(config,os.Stdout))}
 g,err:=gateway.New(config)
 if err!=nil{log.Fatal(err)}
 server:=&http.Server{Addr:"127.0.0.1:8080",Handler:g,ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:30*time.Second,IdleTimeout:60*time.Second}
 log.Fatal(server.ListenAndServe())
}
