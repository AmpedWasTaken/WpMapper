package main

import "testing"

func TestCredentialsForTarget(t *testing.T) {
	base,_:=targetURL("https://example.test/wordpress")
	for _,tc:=range []struct{
		name,configured,user,password string
		wantAuth,wantError bool
	}{
		{"public","","","",false,false},
		{"unbound","","audit","secret",false,true},
		{"bound","https://example.test/wordpress/","audit","secret",true,false},
		{"other host","https://other.test/wordpress","audit","secret",false,false},
		{"other path","https://example.test/other","audit","secret",false,false},
		{"missing password","https://example.test/wordpress","audit","",false,true},
		{"invalid binding","http://example.test/wordpress","audit","secret",false,true},
	}{
		t.Run(tc.name,func(t *testing.T){
			u,p,ok,err:=credentialsForTarget(base,tc.configured,tc.user,tc.password)
			if ok!=tc.wantAuth || (err!=nil)!=tc.wantError {t.Fatalf("unexpected selection: %t %v",ok,err)}
			if !ok && (u!="" || p!=""){t.Fatal("credentials returned for unmatched target")}
			if ok && (u!=tc.user || p!=tc.password){t.Fatal("credentials not returned for bound target")}
		})
	}
}
