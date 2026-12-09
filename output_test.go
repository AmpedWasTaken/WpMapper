package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestTerminalSanitization(t *testing.T) {
	input := "foo\x1b\n\t\u202e\u2066\u2028\u2029bar"
	if got := safe(input); got != "foo       bar" {
		t.Fatalf("unexpected output %q", got)
	}
	if got := safe("café 中文"); got != "café 中文" {
		t.Fatalf("ordinary Unicode changed: %q", got)
	}
}

func TestTableEscapesComponentControls(t *testing.T) {
	var out bytes.Buffer
	r := Report{Target:"https://example.test",Mode:"authenticated",Plugins:[]Component{{Plugin:"demo\x1b\u202e",Version:"1\n2"}},Coverage:[]string{"plugins"}}
	if err := printReport(&out,r,"table"); err != nil { t.Fatal(err) }
	if strings.ContainsAny(out.String(),"\x1b\u202e") || !strings.Contains(out.String(),"1 2") {
		t.Fatalf("unsafe output: %q",out.String())
	}
}
