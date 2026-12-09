package main

import (
	"slices"
	"testing"
)

func TestAssetAttributionUsesKnownInventory(t *testing.T) {
	r := Report{Plugins: confirmedInventory([]Component{
		{Plugin: "widget/main", Version: "1.0-rc.1", Status: "inactive"},
		{Plugin: "shared/one"}, {Plugin: "shared/two"}, {Plugin: "standalone"},
	}), Themes: confirmedInventory([]Component{{Stylesheet: "paper", Status: "active"}})}
	base, _ := targetURL("https://example.test/blog")
	for _, tc := range []struct{ url, state, component string }{
		{"https://example.test/blog/wp-content/plugins/widget/main.js?ver=99", "inferred", "widget/main"},
		{"https://example.test:443/blog/wp-content/themes/paper/style.css?ver=build", "inferred", "paper"},
		{"https://example.test/blog/wp-content/plugins/shared/app.js", "conflicting", ""},
		{"https://example.test/blog/wp-content/plugins/standalone/app.js", "unknown", ""},
		{"https://example.test/blog/wp-content/plugins/stale/app.js", "unknown", ""},
		{"https://cdn.example.test/blog/wp-content/plugins/widget/main.js", "unknown", ""},
		{"https://example.test:8443/blog/wp-content/plugins/widget/main.js", "unknown", ""},
		{"https://example.test/blog2/wp-content/plugins/widget/main.js", "unknown", ""},
		{"https://example.test/blog/wp-content/plugins/widget%2Fmain.js", "unknown", ""},
		{"https://example.test/blog/wp-content/plugins/widget/%2e%2e/other/main.js", "unknown", ""},
	} {
		t.Run(tc.url, func(t *testing.T) {
			p := PageAnalysis{Observations: []Observation{{URL: tc.url}}}
			correlateInventory(&p, base, r)
			a := p.Observations[0].Association
			if a == nil || a.State != tc.state || a.Component != tc.component {
				t.Fatalf("unexpected association %+v", a)
			}
		})
	}
	if r.Plugins[0].Version != "1.0-rc.1" || r.Plugins[0].VersionState != "confirmed" || r.Plugins[0].Status != "inactive" || r.Themes[0].VersionState != "unknown" {
		t.Fatal("inventory overwritten by asset evidence")
	}
}

func TestIndependentAssetVersionLabels(t *testing.T) {
	p := pageResult([]byte(`<script src="a.js?ver=32&amp;ver=32&amp;ver=build"></script><script src="a.js?ver=rc.2"></script>`), "text/html", 200)
	if len(p.Observations) != 2 || !slices.Equal(p.Observations[0].AssetVersionLabels, []string{"32", "build"}) || !slices.Equal(p.Observations[1].AssetVersionLabels, []string{"rc.2"}) {
		t.Fatalf("labels: %+v", p.Observations)
	}
}
