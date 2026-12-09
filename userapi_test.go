package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUserAPIStatus(t *testing.T) {
	for _,status:=range []int{200,401,403,404,405,500} {
		s:=httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
			if r.Method!="HEAD" {t.Error("unexpected method")}
			if u,p,ok:=r.BasicAuth();!ok || u!="audit" || p!="test" {t.Error("missing auth")}
			w.WriteHeader(status)
		}))
		u,_:=targetURL(s.URL)
		got,err:=inspectUserAPI(s.Client(),u,"audit","test")
		s.Close()
		if err!=nil || got.Status!=status || got.Interpretation=="" {t.Fatalf("unexpected result: %+v %v",got,err)}
	}
}
