package main
import("log";"net/http";"net/url";"os";"strconv";"strings";"time";"github.com/srikarreddy-dev/Sentinel/gateway")
func main(){
 raw:=os.Getenv("SENTINEL_UPSTREAMS");if raw==""{raw=os.Getenv("SENTINEL_UPSTREAM")}
 var targets []*url.URL
 for _,s:=range strings.Split(raw,","){u,err:=url.Parse(strings.TrimSpace(s));if err!=nil{log.Fatal("invalid upstream")};targets=append(targets,u)}
 rate,burst:=20.0,40
 var err error
 if s:=os.Getenv("SENTINEL_RPS");s!=""{rate,err=strconv.ParseFloat(s,64);if err!=nil{log.Fatal("invalid rate")}}
 if s:=os.Getenv("SENTINEL_BURST");s!=""{burst,err=strconv.Atoi(s);if err!=nil{log.Fatal("invalid burst")}}
 g,err:=gateway.New(gateway.Config{Upstreams:targets,APIKeys:strings.Split(os.Getenv("SENTINEL_API_KEYS"),","),RequestsPerSecond:rate,Burst:burst,AccessLog:os.Stdout})
 if err!=nil{log.Fatal(err)}
 server:=&http.Server{Addr:"127.0.0.1:8080",Handler:g,ReadHeaderTimeout:5*time.Second,ReadTimeout:15*time.Second,WriteTimeout:30*time.Second,IdleTimeout:60*time.Second}
 log.Fatal(server.ListenAndServe())
}
