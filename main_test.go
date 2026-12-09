package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTargetURL(t *testing.T){
	for _,s:=range []string{"http://example.test","https://user:pass@example.test","https://example.test/?x=1","https://example.test/#x"} {
		if _,err:=targetURL(s);err==nil{t.Errorf("accepted %s",s)}
	}
	if _,err:=targetURL("https://example.test/wordpress");err!=nil{t.Fatal(err)}
}

func TestAudit(t *testing.T){
	s:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
		u,p,ok:=r.BasicAuth()
		if !ok || u!="admin" || p!="test-password" || (r.Method!="GET" && r.Method!="HEAD") {http.Error(w,"denied",401);return}
		w.Header().Set("Content-Type","application/json")
		switch r.URL.Path {
		case "/wordpress/wp-json/wp/v2/users":
			if r.Method!="HEAD" {t.Error("user collection must not be fetched");w.WriteHeader(400);return};w.WriteHeader(403)
		case "/wordpress/wp-json/wp/v2/users/me": w.Write([]byte(`{"id":1}`))
		case "/wordpress/wp-json/wp/v2/plugins": w.Write([]byte(`[{"plugin":"demo","version":"1.0","status":"active"}]`))
		case "/wordpress/wp-json/wp/v2/themes": w.Write([]byte(`[{"stylesheet":"demo-theme","version":"2.0","status":"inactive"}]`))
		default: http.NotFound(w,r)
		}
	}));defer s.Close()
	u,err:=targetURL(s.URL+"/wordpress");if err!=nil{t.Fatal(err)}
	r,err:=audit(s.Client(),u,"admin","test-password")
	if err!=nil || len(r.Plugins)!=1 || len(r.Themes)!=1 || len(r.Coverage)!=3 || r.UserAPI==nil || r.UserAPI.Status!=403{t.Fatalf("unexpected report: %+v %v",r,err)}
	if _,err:=audit(s.Client(),u,"admin","wrong");err==nil{t.Fatal("invalid credentials accepted")}
}

func TestMissingCredentials(t *testing.T){
	u,_:=targetURL("https://example.test")
	if _,err:=audit(client(),u,"","");err==nil{t.Fatal("missing credentials accepted")}
}
