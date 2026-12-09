package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestTransport(t *testing.T) {
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/site" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected request")
			w.WriteHeader(400)
			return
		}
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		w.WriteHeader(200)
	}))
	defer s.Close()
	u, err := targetURL(s.URL + "/site")
	if err != nil {
		t.Fatal(err)
	}
	r, err := inspectTransport(s.Client(), u)
	if err != nil || !r.TLSVerified || len(r.Headers) != 5 || !r.Headers[0].Present || r.Headers[1].Present {
		t.Fatalf("unexpected report: %+v %v", r, err)
	}
}

func TestRestrictedPage(t *testing.T) {
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(403) }))
	defer s.Close()
	u, _ := targetURL(s.URL)
	r, err := inspectTransport(s.Client(), u)
	if err != nil || r.Status != 403 || len(r.Headers) != 0 {
		t.Fatalf("unexpected report: %+v %v", r, err)
	}
}
