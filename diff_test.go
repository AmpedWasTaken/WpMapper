package main

import "testing"

func TestCompareReports(t *testing.T) {
	a:=Report{Core:"6.8",Coverage:[]string{"core","plugins","themes"},Plugins:[]Component{{Name:"a",Version:"1"},{Name:"b",Version:"1"}},Themes:[]Component{{Name:"x",Version:"1"}}}
	b:=Report{Core:"6.9",Coverage:[]string{"core","plugins"},Plugins:[]Component{{Name:"a",Version:"2"},{Name:"c",Version:"1"}}}
	got:=compareReports(a,b)
	if len(got.Changes)!=4 {t.Fatalf("expected 4 changes: %+v",got)}
	if len(got.Skipped)!=1 || got.Skipped[0]!="themes" {t.Fatalf("unexpected coverage: %+v",got)}
	if got.Changes[2].Field!="removed" || got.Changes[3].Field!="added" {t.Fatalf("unexpected changes: %+v",got)}
}

func TestEmptyCoveredInventory(t *testing.T) {
	a:=Report{Coverage:[]string{"plugins"},Plugins:[]Component{{Name:"a",Version:"1"}}}
	b:=Report{Coverage:[]string{"plugins"},Plugins:[]Component{}}
	got:=compareReports(a,b)
	if len(got.Changes)!=1 || got.Changes[0].Field!="removed" {t.Fatalf("expected removal: %+v",got)}
}

func TestIdenticalReports(t *testing.T) {
	a:=Report{Core:"6.9",Coverage:[]string{"core"}}
	if got:=compareReports(a,a);len(got.Changes)!=0 {t.Fatalf("unexpected changes: %+v",got)}
}
