package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestPublicInventoryNotAssessed(t *testing.T) {
	t.Setenv("NO_COLOR", "1")
	r := Report{Mode: "public", Target: "https://example.test", Plugins: []Component{}, Themes: []Component{}, Coverage: []string{"transport", "html"}}
	var out bytes.Buffer
	if err := printReport(&out, r, "table"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "inventory: not assessed") || strings.Contains(out.String(), "MIN PHP") {
		t.Fatalf("misleading public inventory output: %q", out.String())
	}
	out.Reset()
	if err := printReport(&out, r, "json"); err != nil {
		t.Fatal(err)
	}
	var exported Report
	if err := json.Unmarshal(out.Bytes(), &exported); err != nil {
		t.Fatal(err)
	}
	if exported.ComponentInventoryStatus != "not_assessed" {
		t.Fatalf("missing public inventory status: %+v", exported)
	}
}
