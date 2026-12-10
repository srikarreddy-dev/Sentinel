package main

import (
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/srikarreddy-dev/Sentinel/gateway"
)

func main() {
	upstream, err := url.Parse(os.Getenv("SENTINEL_UPSTREAM"))
	if err != nil { log.Fatal(err) }
	rate, _ := strconv.ParseFloat(os.Getenv("SENTINEL_RPS"), 64)
	burst, _ := strconv.Atoi(os.Getenv("SENTINEL_BURST"))
	if rate == 0 { rate = 20 }
	if burst == 0 { burst = 40 }
	keys := strings.Split(os.Getenv("SENTINEL_API_KEYS"), ",")
	g, err := gateway.New(gateway.Config{Upstream: upstream, APIKeys: keys, RequestsPerSecond: rate, Burst: burst})
	if err != nil { log.Fatal(err) }
	server := &http.Server{Addr: ":8080", Handler: g, ReadHeaderTimeout: 5*time.Second, IdleTimeout: 60*time.Second}
	log.Printf("Sentinel listening on %s", server.Addr)
	log.Fatal(server.ListenAndServe())
}
