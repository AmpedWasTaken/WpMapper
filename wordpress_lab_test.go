package main

import (
	"bytes"
	"encoding/json"
	"net"
	"os"
	"slices"
	"testing"
)

// Opt-in integration test for a real local WordPress with the testdata plugin
// and stock Twenty Twenty-Five 1.3 activated. See README for setup.
func TestWordPressLab(t *testing.T) {
	if os.Getenv("WPMAPPER_TEST_WORDPRESS") != "1" {
		t.Skip("requires the local WordPress fixture")
	}
	target, user, password := os.Getenv("WPMAPPER_AUTH_URL"), os.Getenv("WPMAPPER_USER"), os.Getenv("WPMAPPER_APP_PASSWORD")
	base, err := targetURL(target)
	if err != nil || !net.ParseIP(base.Hostname()).IsLoopback() || user == "" || password == "" {
		t.Fatal("fixture requires a loopback HTTPS IP and application credentials")
	}
	for _, mode := range []string{"public", "authenticated"} {
		t.Run(mode, func(t *testing.T) {
			if mode == "public" {
				for _, key := range []string{"WPMAPPER_AUTH_URL", "WPMAPPER_USER", "WPMAPPER_APP_PASSWORD"} {
					t.Setenv(key, "")
				}
			}
			var out, stderr bytes.Buffer
			if err := run([]string{"-url", target, "-format", "json"}, &out, &stderr); err != nil {
				t.Fatal(err)
			}
			var r Report
			if err := json.Unmarshal(out.Bytes(), &r); err != nil {
				t.Fatal(err)
			}
			if r.Mode != mode || r.Transport == nil || !r.Transport.TLSVerified || r.Transport.Page.Analysis != "complete" {
				t.Fatalf("incomplete %s report", mode)
			}
			if os.Getenv("WPMAPPER_TEST_EXTENDED") == "1" {
				checkLabFiles(t, r)
			}
			for _, tc := range []struct{ group, id, label, version string }{
				{"plugins", "evidence-lab/evidence", "44", "1.4.0-rc.2"},
				{"themes", "twentytwentyfive", "lab-build", "1.3"},
			} {
				i := slices.IndexFunc(r.Transport.Page.Observations, func(o Observation) bool {
					return slices.Contains(o.AssetVersionLabels, tc.label) && (mode == "public" || (o.Association != nil && o.Association.Component == tc.id))
				})
				if i < 0 {
					t.Fatalf("missing %s asset label %q", tc.group, tc.label)
				}
				o := r.Transport.Page.Observations[i]
				if mode == "public" {
					if o.Association != nil || len(r.Plugins)+len(r.Themes) != 0 {
						t.Fatal("public evidence promoted to inventory")
					}
					continue
				}
				if o.Association.State != "inferred" || o.Association.Inventory != tc.group || r.InventorySources[tc.group] == "" {
					t.Fatalf("missing provenance: %+v", o)
				}
				items := r.Plugins
				if tc.group == "themes" {
					items = r.Themes
				}
				if !slices.ContainsFunc(items, func(c Component) bool {
					return (c.Plugin == tc.id || c.Stylesheet == tc.id) && c.Version == tc.version && c.VersionState == "confirmed" && c.Status == "active"
				}) {
					t.Fatalf("expected installed %s %s", tc.id, tc.version)
				}
			}
		})
	}
}

func checkLabFiles(t *testing.T, r Report) {
	t.Helper()
	if r.Mode == "public" {
		if len(r.MustUsePlugins)+len(r.DropIns) > 0 {
			t.Fatal("extended inventory in public report")
		}
		return
	}
	for _, tc := range []struct {
		group, id, version string
		items              []Component
	}{
		{"must_use_plugins", "wpmapper-test-loader.php", "3.1-rc.2", r.MustUsePlugins},
		{"drop_ins", "maintenance.php", "2.4", r.DropIns},
	} {
		if !slices.Contains(r.Coverage, tc.group) || r.InventorySources[tc.group] == "" {
			t.Fatalf("missing source for %s", tc.group)
		}
		if !slices.ContainsFunc(tc.items, func(c Component) bool {
			return c.Plugin == tc.id && c.Version == tc.version && c.IdentityState == "confirmed" && c.VersionState == "confirmed" && c.StatusState == "unknown"
		}) {
			t.Fatalf("missing verified %s %s", tc.id, tc.version)
		}
	}
}
