package main

import (
	"errors"
	"net/url"
	"strings"
)

// Credentials are bound to an explicit installation URL, not every site
// supplied to the CLI. A mismatch selects public mode without credentials.
func credentialsForTarget(base *url.URL, configured, username, password string)(string,string,bool,error) {
	if configured=="" {
		if username!="" || password!="" {
			return "","",false,errors.New("set WPMAPPER_AUTH_URL before using application credentials")
		}
		return "","",false,nil
	}
	bound,err:=targetURL(configured)
	if err!=nil {return "","",false,errors.New("invalid WPMAPPER_AUTH_URL")}
	if strings.TrimRight(bound.String(),"/")!=strings.TrimRight(base.String(),"/") {
		return "","",false,nil
	}
	if username=="" || password=="" {return "","",false,errors.New("missing credentials for configured installation")}
	return username,password,true,nil
}
