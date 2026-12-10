package gateway

import (
 "encoding/json"
 "io"
 "net/http"
 "sync"
 "sync/atomic"
 "time"
)

type Metrics struct {
 Total uint64 `json:"total"`
 InFlight int64 `json:"in_flight"`
 Responses2xx uint64 `json:"responses_2xx"`
 Responses4xx uint64 `json:"responses_4xx"`
 Responses5xx uint64 `json:"responses_5xx"`
 Other uint64 `json:"other"`
 TotalMicros uint64 `json:"total_micros"`
}
type observer struct {
 total,success,client,server,other,micros atomic.Uint64
 active atomic.Int64
 mu sync.Mutex
 writer io.Writer
}
func (o *observer) snapshot() Metrics {
 return Metrics{o.total.Load(),o.active.Load(),o.success.Load(),o.client.Load(),o.server.Load(),o.other.Load(),o.micros.Load()}
}
type statusWriter struct {
 http.ResponseWriter
 status int
}
func(w *statusWriter) Unwrap() http.ResponseWriter{return w.ResponseWriter}
func(w *statusWriter) WriteHeader(code int){
 if code>=200||code==101{
  if w.status!=0{return}
  w.status=code
 }
 w.ResponseWriter.WriteHeader(code)
}
func(w *statusWriter) Write(p []byte)(int,error){
 if w.status==0{w.WriteHeader(http.StatusOK)}
 return w.ResponseWriter.Write(p)
}
func(o *observer) wrap(w http.ResponseWriter,r *http.Request,next http.HandlerFunc){
 start:=time.Now()
 o.active.Add(1)
 o.total.Add(1)
 sw:=&statusWriter{ResponseWriter:w}
 defer func(){
  o.active.Add(-1)
  status:=sw.status
  if status==0{status=200}
  switch status/100{case 2:o.success.Add(1);case 4:o.client.Add(1);case 5:o.server.Add(1);default:o.other.Add(1)}
  elapsed:=time.Since(start).Microseconds()
  o.micros.Add(uint64(elapsed))
  if o.writer!=nil{
   o.mu.Lock()
   defer o.mu.Unlock()
   // No URL, headers, body, remote address or credentials.
   _=json.NewEncoder(o.writer).Encode(struct{Status int `json:"status"`;DurationMicros int64 `json:"duration_micros"`}{status,elapsed})
  }
 }()
 next(sw,r)
}
