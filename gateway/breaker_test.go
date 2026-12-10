package gateway
import (
 "net/http"
 "testing"
 "time"
)
type transportFunc func(*http.Request)(*http.Response,error)
func(f transportFunc)RoundTrip(r *http.Request)(*http.Response,error){return f(r)}
func TestBreakerRecovery(t *testing.T){
 calls,status:=0,503
 b,err:=NewBreaker(transportFunc(func(_ *http.Request)(*http.Response,error){calls++;return &http.Response{StatusCode:status},nil}),2,time.Second)
 if err!=nil{t.Fatal(err)}
 now:=time.Unix(100,0);b.now=func()time.Time{return now}
 r,_:=http.NewRequest("GET","http://localhost",nil)
 b.RoundTrip(r);b.RoundTrip(r)
 if _,err:=b.RoundTrip(r);err==nil||calls!=2{t.Fatal("not open")}
 now=now.Add(time.Second);status=200
 if _,err:=b.RoundTrip(r);err!=nil{t.Fatal(err)}
 if _,err:=b.RoundTrip(r);err!=nil||calls!=4{t.Fatal("not recovered")}
}
