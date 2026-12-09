package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestReportRedactsAssetReferences(t *testing.T) {
	r := Report{Transport: &TransportReport{Page: PageAnalysis{
		Observations: []Observation{
			{Kind: "script", Value: "/asset.js?token=private-value&ver=42#private-fragment", URL: "https://example.test/asset.js?token=private-value&ver=42#private-fragment", AssetVersionLabels: []string{"42"}, Occurrences: 2},
			{Kind: "metadata", Value: "Text? preserved"},
		},
	}}}
	for _, format := range []string{"json", "table"} {
		var out bytes.Buffer
		if err := printReport(&out, r, format); err != nil {
			t.Fatal(err)
		}
		if strings.Contains(out.String(), "private-value") || strings.Contains(out.String(), "private-fragment") {
			t.Fatalf("private query or fragment included in %s report", format)
		}
		if !strings.Contains(out.String(), "/asset.js") || !strings.Contains(out.String(), "Text? preserved") {
			t.Fatalf("missing observation in %s report", format)
		}
		if format == "json" {
			var exported Report
			if err := json.Unmarshal(out.Bytes(), &exported); err != nil {
				t.Fatal(err)
			}
			o := exported.Transport.Page.Observations[0]
			if o.Value != "/asset.js" || o.URL != "https://example.test/asset.js" || o.Occurrences != 2 || len(o.AssetVersionLabels) != 1 || o.AssetVersionLabels[0] != "42" {
				t.Fatalf("unexpected exported observation: %+v", o)
			}
		}
	}
	if !strings.Contains(r.Transport.Page.Observations[0].Value, "private-value") {
		t.Fatal("original observation was mutated")
	}
}

func TestRedactReference(t *testing.T) {
	for raw, want := range map[string]string{
		"": "",
		"asset.css?": "asset.css",
		"/asset.css?bad=%ZZ#secret": "/asset.css",
		"//example.test/a.js#secret": "//example.test/a.js",
		"/a%3Fb.js?x=y": "/a%3Fb.js",
		"https://example.test/a.js": "https://example.test/a.js",
	} {
		if got := redactReference(raw); got != want {
			t.Errorf("redactReference(%q) = %q; want %q", raw, got, want)
		}
	}
}
