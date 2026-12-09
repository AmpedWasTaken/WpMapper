package main

import (
	"fmt"
	"testing"
)

type fixtureAccuracy struct {
	Expected, Observed, Matched, Unexpected, Missing, UnknownVersion, WrongVersion, CorrectVersion, Duplicates int
}

// measureFixtureAccuracy compares synthetic expected and observed inventories.
// Duplicate observations cannot inflate recall or version accuracy.
func measureFixtureAccuracy(expected, observed []Component) fixtureAccuracy {
	result := fixtureAccuracy{}
	want := map[string]string{}
	for _, c := range expected {
		want[c.Plugin] = c.Version
	}
	got := map[string][]string{}
	for _, c := range observed {
		got[c.Plugin] = append(got[c.Plugin], c.Version)
	}
	result.Expected, result.Observed = len(want), len(got)
	for id, versions := range got {
		result.Duplicates += len(versions)-1
		version, ok := want[id]
		if !ok {
			result.Unexpected++
			continue
		}
		result.Matched++
		if len(versions) != 1 {
			result.UnknownVersion++
			continue
		}
		switch {
		case versions[0] == "":
			result.UnknownVersion++
		case versions[0] == version:
			result.CorrectVersion++
		default:
			result.WrongVersion++
		}
	}
	result.Missing = result.Expected-result.Matched
	return result
}

func syntheticInventory(n int) []Component {
	result := make([]Component,0,n)
	for i:=0;i<n;i++ {
		result=append(result,Component{Plugin:fmt.Sprintf("fixture-%03d",i),Version:fmt.Sprintf("1.%d.0",i),Status:"active"})
	}
	return result
}

func TestFixtureAccuracyExact(t *testing.T) {
	expected:=syntheticInventory(60)
	got:=measureFixtureAccuracy(expected,expected)
	if got.Expected!=60 || got.Matched!=60 || got.CorrectVersion!=60 || got.Unexpected!=0 || got.Missing!=0 || got.Duplicates!=0 {
		t.Fatalf("unexpected accuracy: %+v",got)
	}
}

func TestFixtureAccuracyIncomplete(t *testing.T) {
	expected:=syntheticInventory(60)
	observed:=append([]Component(nil),expected[:50]...)
	observed[0].Version=""
	observed[1].Version="0.0.1"
	observed=append(observed,Component{Plugin:observed[2].Plugin,Version:"9.9.9"},Component{Plugin:"unexpected-fixture",Version:"1.0"})
	got:=measureFixtureAccuracy(expected,observed)
	if got.Matched!=50 || got.Missing!=10 || got.Unexpected!=1 || got.Duplicates!=1 || got.UnknownVersion!=2 || got.WrongVersion!=1 || got.CorrectVersion!=47 {
		t.Fatalf("unexpected accuracy: %+v",got)
	}
}

func TestFixtureAccuracyEmpty(t *testing.T) {
	got:=measureFixtureAccuracy(syntheticInventory(3),nil)
	if got.Missing!=3 || got.Matched!=0 || got.CorrectVersion!=0 {
		t.Fatalf("unexpected accuracy: %+v",got)
	}
}

func TestFixtureVersionStringsRemainDistinct(t *testing.T) {
	expected:=[]Component{{Plugin:"fixture",Version:"2.0.0-rc.1"}}
	for _,v:=range []string{"2.0.0","2.0.0-rc.2","2.0.0-beta.1"} {
		got:=measureFixtureAccuracy(expected,[]Component{{Plugin:"fixture",Version:v}})
		if got.WrongVersion!=1 || got.CorrectVersion!=0 {t.Fatalf("incorrect version equivalence for %q",v)}
	}
}

func BenchmarkFixtureAccuracy(b *testing.B) {
	expected:=syntheticInventory(60)
	b.ReportAllocs()
	for i:=0;i<b.N;i++ {measureFixtureAccuracy(expected,expected)}
}
