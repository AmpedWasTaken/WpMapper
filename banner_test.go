package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestBannerStyles(t *testing.T) {
	var plain, colored bytes.Buffer
	if err := printBanner(&plain, false); err != nil {
		t.Fatal(err)
	}
	if err := printBanner(&colored, true); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plain.String(), "WPMAPPER") || strings.Contains(plain.String(), "\x1b") {
		t.Fatal("invalid plain banner")
	}
	for _, s := range []string{"\x1b[38;2;35;113;177m", "\x1b[38;2;245;250;255m", "\x1b[0m"} {
		if !strings.Contains(colored.String(), s) {
			t.Errorf("missing gradient sequence %q", s)
		}
	}
}

func TestBannerOutputPolicy(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("CLICOLOR", "")
	t.Setenv("CLICOLOR_FORCE", "")
	var out bytes.Buffer
	if bannerColorEnabled(&out) {
		t.Fatal("redirected output must be plain by default")
	}
	t.Setenv("CLICOLOR_FORCE", "1")
	if !bannerColorEnabled(&out) {
		t.Fatal("explicit color override not honored")
	}
	t.Setenv("NO_COLOR", "1")
	if bannerColorEnabled(&out) {
		t.Fatal("NO_COLOR must disable the gradient")
	}
}

func TestJSONReportHasNoBanner(t *testing.T) {
	t.Setenv("CLICOLOR_FORCE", "1")
	var out bytes.Buffer
	if err := printReport(&out, Report{Target: "https://example.test", Mode: "public"}, "json"); err != nil {
		t.Fatal(err)
	}
	if !json.Valid(out.Bytes()) || strings.Contains(out.String(), "WPMAPPER") || strings.Contains(out.String(), "\x1b") {
		t.Fatal("JSON output contains terminal decoration")
	}
}
