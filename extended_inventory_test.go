package main

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestSupplementalPluginInventory(t *testing.T) {
	r := Report{InventorySources: make(map[string]string), Plugins: []Component{{Plugin: "standard"}}}
	const source = "https://example.test/wp-json/wp/v2/users/me?_fields=id,wpmapper_plugin_inventory"
	r.addExtendedInventory(json.RawMessage(`{"must_use_plugins":[{"plugin":"loader.php","version":"2.2-beta","status":"active"}],"drop_ins":[{"plugin":"maintenance.php"}]}`), source)
	if len(r.Plugins) != 1 || len(r.MustUsePlugins) != 1 || len(r.DropIns) != 1 || len(r.Coverage) != 2 || len(r.Limitations) != 0 {
		t.Fatalf("inventory: %+v", r)
	}
	mu, drop := r.MustUsePlugins[0], r.DropIns[0]
	if mu.Version != "2.2-beta" || mu.VersionState != "confirmed" || mu.StatusState != "unknown" || drop.VersionState != "unknown" || drop.IdentityState != "confirmed" {
		t.Fatal("inventory claim mixed with runtime state")
	}
	for _, group := range []string{"must_use_plugins", "drop_ins"} {
		if r.InventorySources[group] != source {
			t.Fatalf("missing source for %s", group)
		}
	}
	var out bytes.Buffer
	if err := printReport(&out, r, "table"); err != nil || !strings.Contains(out.String(), "loader.php") || !strings.Contains(out.String(), "maintenance.php") {
		t.Fatalf("missing terminal inventory: %v", err)
	}
}

func TestSupplementalPluginValidation(t *testing.T) {
	for _, raw := range []string{`null`, `{}`, `[{"plugin":"dup.php"},{"plugin":"dup.php"}]`, `[{"plugin":"../bad.php"}]`, `[{"plugin":"hidden.php","version":{}}]`} {
		r := Report{InventorySources: make(map[string]string)}
		r.addExtendedInventory(json.RawMessage(`{"must_use_plugins":`+raw+`,"drop_ins":[]}`), "source")
		if !slices.Equal(r.Coverage, []string{"drop_ins"}) || len(r.Limitations) != 1 {
			t.Errorf("%s: %+v", raw, r)
		}
	}
	for _, s := range []string{"", "null"} {
		var r Report
		r.addExtendedInventory(json.RawMessage(s), "")
		if len(r.Coverage)+len(r.Limitations) != 0 {
			t.Fatalf("absent optional data changed report: %+v", r)
		}
	}
}
