package main

import (
	"net/url"
	"strings"
)

// reportForExport removes raw query strings and fragments from asset
// references before printing or exporting. Keep the original in-memory
// observations unchanged. Explicit asset version labels remain separate.
func reportForExport(r Report) Report {
	if r.Transport == nil {
		return r
	}
	transport := *r.Transport
	page := transport.Page
	if page.Observations != nil {
		page.Observations = append([]Observation{}, page.Observations...)
	}
	for i := range page.Observations {
		o := &page.Observations[i]
		if o.Kind == "metadata" {
			continue
		}
		o.Value = redactReference(o.Value)
		o.URL = redactReference(o.URL)
	}
	transport.Page = page
	r.Transport = &transport
	return r
}

func redactReference(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		// Avoid echoing malformed query or fragment values.
		if i := strings.IndexAny(raw, "?#"); i >= 0 {
			return raw[:i]
		}
		return raw
	}
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	u.RawFragment = ""
	u.User = nil
	return u.String()
}
