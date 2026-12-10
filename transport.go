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
	Name    string "json:\"name\""
	Present bool   "json:\"present\""
}
type TransportReport struct {
	Page              PageAnalysis        "json:\"page\""
	Status            int                 "json:\"http_status\""
	TLSVerified       bool                "json:\"tls_verified\""
	CertificateExpiry string              "json:\"certificate_expiry,omitempty\""
	Headers           []HeaderObservation "json:\"headers\""
}

// inspectTransport checks only the operator-supplied page. Additional
// fingerprint requests are performed separately and remain same-origin.
func inspectTransport(c *http.Client, base *url.URL) (TransportReport, error) {
	r := TransportReport{Headers: []HeaderObservation{}}
	req, err := http.NewRequest(http.MethodGet, base.String(), nil)
	if err != nil {
		return r, errors.New("invalid request")
	}
	req.Header.Set("User-Agent", "WpMapper/0.3")
	resp, err := c.Do(req)
	if err != nil {
		return r, errors.New("HTTPS check failed")
	}
	defer resp.Body.Close()
	r.Status = resp.StatusCode
	r.Page = analyzePage(resp, base)
	if resp.TLS != nil && len(resp.TLS.VerifiedChains) > 0 {
		r.TLSVerified = true
		if len(resp.TLS.PeerCertificates) > 0 {
			r.CertificateExpiry = resp.TLS.PeerCertificates[0].NotAfter.UTC().Format(time.RFC3339)
		}
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		for _, name := range []string{"Strict-Transport-Security", "Content-Security-Policy", "X-Content-Type-Options", "Referrer-Policy", "Permissions-Policy"} {
			r.Headers = append(r.Headers, HeaderObservation{name, strings.TrimSpace(resp.Header.Get(name)) != ""})
		}
	}
	return r, nil
}

func printTransport(w io.Writer, r TransportReport) {
	fmt.Fprintf(w, "HTTP status: %d\nTLS verified: %t\nCertificate expiry: %s\n", r.Status, r.TLSVerified, r.CertificateExpiry)
	for _, h := range r.Headers {
		status := "not observed"
		if h.Present {
			status = "present"
		}
		fmt.Fprintf(w, "%s: %s\n", h.Name, status)
	}
	p := r.Page
	fmt.Fprintf(w, "Page: %s %s | %s (%s)\n", p.Method, safe(p.Source), p.Kind, p.Analysis)
	if p.Charset != "" {
		fmt.Fprintf(w, "Charset: %s | HTML comments: %d\n", p.Charset, p.Comments)
	}
	for _, o := range p.Observations {
		value := o.URL
		if value == "" {
			value = o.Value
		}
		fmt.Fprintf(w, "%s %s[%s] %s (token %d, seen %d)", o.Kind, o.Element, o.Attribute, safe(value), o.FirstToken, o.Occurrences)
		if o.Name != "" {
			fmt.Fprintf(w, " | %s", safe(o.Name))
		}
		if a := o.Association; a != nil {
			fmt.Fprintf(w, " | %s %s", a.State, safe(a.Component))
		}
		fmt.Fprintln(w)
	}
	if p.Limitation != "" {
		fmt.Fprintln(w, p.Limitation)
	}
	fmt.Fprintln(w, "Header presence alone does not establish a secure configuration.")
}
