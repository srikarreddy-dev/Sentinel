package gateway
import (
 "errors"
 "net/http"
 "sync"
 "time"
)
// Breaker wraps an upstream transport with a consecutive-failure circuit breaker.
type Breaker struct {
 mu sync.Mutex
 transport http.RoundTripper
 threshold int
 cooldown time.Duration
 failures int
 opened time.Time
 probing bool
 generation uint64
 now func()time.Time
}
func NewBreaker(transport http.RoundTripper, threshold int, cooldown time.Duration) (*Breaker,error) {
 if transport==nil||threshold<1||cooldown<=0 {return nil,errors.New("invalid breaker configuration")}
 return &Breaker{transport:transport,threshold:threshold,cooldown:cooldown,now:time.Now},nil
}
func (b *Breaker) RoundTrip(r *http.Request)(*http.Response,error){
 b.mu.Lock()
 probe:=!b.opened.IsZero()
 if probe {
  if b.probing||b.now().Sub(b.opened)<b.cooldown {b.mu.Unlock();return nil,errors.New("upstream circuit open")}
  b.probing=true
 }
 generation:=b.generation
 b.mu.Unlock()
 response,err:=b.transport.RoundTrip(r)
 failed:=err!=nil||(response!=nil&&response.StatusCode>=500)
 b.mu.Lock()
 defer b.mu.Unlock()
 if generation!=b.generation {return response,err}
 if probe {
  b.probing=false
  b.generation++
  if failed {b.opened=b.now()}else{b.opened=time.Time{};b.failures=0}
 }else if failed{
  b.failures++
  if b.failures>=b.threshold{b.opened=b.now();b.generation++}
 }else{b.failures=0}
 return response,err
}
