package main

import "testing"

func TestDecodeJSONResponse(t *testing.T) {
	for _, tc := range []struct {
		name, media, body string
		wantError bool
	}{
		{"json", "application/json; charset=utf-8", "{\"id\":1}", false},
		{"vendor json", "application/vnd.example+json", "{\"id\":1}", false},
		{"html", "text/html", "<html>Sign in</html>", true},
		{"mislabeled HTML", "application/json", "<!DOCTYPE html><html></html>", true},
		{"empty", "application/json", " ", true},
		{"missing content type", "", "{\"id\":1}", true},
		{"invalid JSON", "application/json", "{", true},
		{"plain text", "text/plain", "{\"id\":1}", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out struct { ID int }
			err := decodeJSONResponse(tc.media, []byte(tc.body), &out)
			if (err != nil) != tc.wantError {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tc.wantError && out.ID != 1 {
				t.Fatalf("unexpected decoded value: %+v", out)
			}
		})
	}
}
