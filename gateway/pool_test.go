package gateway
import("testing";"net/http";"net/http/httptest";"net/url";"fmt")
func TestRoundRobinPool(t *testing.T){
 a:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){fmt.Fprint(w,"a")}));defer a.Close()
 b:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){fmt.Fprint(w,"b")}));defer b.Close()
 ua,_:=url.Parse(a.URL);ub,_:=url.Parse(b.URL)
 g,err:=New(Config{Upstreams:[]*url.URL{ua,ub},APIKeys:[]string{"test-key"},RequestsPerSecond:1,Burst:10})
 if err!=nil{t.Fatal(err)}
 for _,want:=range []string{"a","b","a","b"}{req:=httptest.NewRequest("GET","/test",nil);req.Header.Set("X-API-Key","test-key");rec:=httptest.NewRecorder();g.ServeHTTP(rec,req);if rec.Code!=200||rec.Body.String()!=want{t.Fatal(rec.Code,rec.Body.String())}}
}
