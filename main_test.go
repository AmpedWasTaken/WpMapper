package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestComponents(t *testing.T) {
	got, err := components(strings.NewReader(`[{"name":"z","version":"1"},{"name":"a","update":"available"}]`))
	if err != nil { t.Fatal(err) }
	if len(got)!=2 || got[0].Name!="a" || got[0].Version!="unknown" || got[1].Update!="unknown" { t.Fatalf("unexpected result: %+v",got) }
}

func TestInvalidComponents(t *testing.T) {
	for _, input := range []string{`null`, `{}`, `[{}]`, `[{"name":"a"},{"name":"a"}]`, `[] []`} {
		if _, err := components(strings.NewReader(input)); err == nil { t.Errorf("accepted %s",input) }
	}
}

func TestReport(t *testing.T) {
	var b bytes.Buffer
	r := Report{Core:"6.9", Plugins:[]Component{{Name:"demo",Version:"1.0",Status:"active"}}, Themes:[]Component{}}
	if err := writeReport(&b,r,"json"); err != nil { t.Fatal(err) }
	var out Report
	if err:=json.Unmarshal(b.Bytes(),&out); err!=nil || len(out.Plugins)!=1 { t.Fatalf("invalid report: %v",err) }
}

func TestSafe(t *testing.T) {
	if got:=safe("x\x1b\ny"); got!="x  y" { t.Fatalf("unexpected %q",got) }
}

func TestMissingInput(t *testing.T) {
	if err:=run(nil,&bytes.Buffer{},&bytes.Buffer{}); err==nil { t.Fatal("missing input accepted") }
}
