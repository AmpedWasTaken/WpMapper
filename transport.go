package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type HeaderObservation struct {
	Name string `json:"name"`
	Present bool `json:"present"`
}
type TransportReport struct {
	Status int `json:"http_status"`
	TLSVerified bool `json:"tls_verified"`
	CertificateExpiry string `json:"certificate_expiry,omitempty"`
	Headers []HeaderObservation `json:"headers"`
}

// inspectTransport checks only the operator-supplied page. It does not crawl,
// infer component versions, follow redirects or access any additional paths.
func inspectTransport(c *http.Client,base *url.URL)(TransportReport,error) {
	r:=TransportReport{Headers:[]HeaderObservation{}}
	req,err:=http.NewRequest(http.MethodHead,base.String(),nil)
	if err!=nil{return r,errors.New("invalid request")}
	req.Header.Set("User-Agent","WpMapper/0.2")
	resp,err:=c.Do(req)
	if err!=nil{return r,errors.New("HTTPS check failed")}
	defer resp.Body.Close()
	r.Status=resp.StatusCode
	if resp.TLS!=nil && len(resp.TLS.VerifiedChains)>0 {
		r.TLSVerified=true
		if len(resp.TLS.PeerCertificates)>0 {r.CertificateExpiry=resp.TLS.PeerCertificates[0].NotAfter.UTC().Format(time.RFC3339)}
	}
	if resp.StatusCode>=200 && resp.StatusCode<300 {
		for _,name:=range []string{"Strict-Transport-Security","Content-Security-Policy","X-Content-Type-Options","Referrer-Policy","Permissions-Policy"} {
			r.Headers=append(r.Headers,HeaderObservation{name,strings.TrimSpace(resp.Header.Get(name))!=""})
		}
	}
	return r,nil
}

func printTransport(w io.Writer,r TransportReport) {
	fmt.Fprintf(w,"HTTP status: %d\nTLS verified: %t\nCertificate expiry: %s\n",r.Status,r.TLSVerified,r.CertificateExpiry)
	for _,h:=range r.Headers {
		status:="not observed"
		if h.Present {status="present"}
		fmt.Fprintf(w,"%s: %s\n",h.Name,status)
	}
	fmt.Fprintln(w,"Header presence alone does not establish a secure configuration.")
}
