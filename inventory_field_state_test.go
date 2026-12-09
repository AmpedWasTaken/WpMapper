package main

import "testing"

func TestInventoryFieldStates(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  string
	}{
		{"", "unknown"},
		{"  ", "unknown"},
		{"1.4.0-rc.2", "confirmed"},
		{"active", "confirmed"},
		{"custom-build", "confirmed"},
		{" 1.4", "invalid"},
		{"1.4\n2", "invalid"},
		{"1.4\u202e", "invalid"},
	} {
		if got := fieldState(tc.value); got != tc.want {
			t.Errorf("fieldState(%q) = %q; want %q", tc.value, got, tc.want)
		}
	}
}

func TestInventoryPreservesInvalidFieldEvidence(t *testing.T) {
	items := confirmedInventory([]Component{{Plugin: "fixture", Version: "1\n2", Status: ""}})
	if items[0].IdentityState != "confirmed" || items[0].VersionState != "invalid" || items[0].Version != "1\n2" || items[0].StatusState != "unknown" {
		t.Fatalf("unexpected inventory states: %+v", items[0])
	}
}
