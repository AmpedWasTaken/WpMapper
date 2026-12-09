package main

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
)

type UserAPIObservation struct {
	Status int `json:"http_status"`
	Interpretation string `json:"interpretation"`
}

// inspectUserAPI records an authenticated HEAD response only. It never
// requests, parses, or reports a user list. HEAD is not proof of GET access.
func inspectUserAPI(c *http.Client,base *url.URL,username,password string)(UserAPIObservation,error) {
	var observation UserAPIObservation
	if username=="" || password=="" {return observation,errors.New("credentials required")}
	u:=*base
	u.Path=strings.TrimRight(base.Path,"/")+"/wp-json/wp/v2/users"
	u.RawPath=""
	req,err:=http.NewRequest(http.MethodHead,u.String(),nil)
	if err!=nil {return observation,errors.New("invalid request")}
	req.SetBasicAuth(username,password)
	req.Header.Set("Accept","application/json")
	req.Header.Set("User-Agent","WpMapper/0.2")
	resp,err:=c.Do(req)
	if err!=nil {return observation,errors.New("user API status check failed")}
	defer resp.Body.Close()
	observation.Status=resp.StatusCode
	switch resp.StatusCode {
	case 200,204: observation.Interpretation="HEAD accepted; user data access not established"
	case 401,403: observation.Interpretation="HEAD denied for this account"
	case 404: observation.Interpretation="HEAD route unavailable or concealed"
	case 405,501: observation.Interpretation="HEAD not supported"
	default: observation.Interpretation="inconclusive"
	}
	return observation,nil
}
