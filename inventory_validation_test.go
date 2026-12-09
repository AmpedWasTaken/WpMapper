package main

import "testing"

func TestValidateInventory(t *testing.T) {
	for _, tc := range []struct {
		name string
		items []Component
		themes, invalid bool
	}{
		{"missing",nil,false,true},
		{"empty",[]Component{},false,false},
		{"valid",[]Component{{Plugin:"demo",Version:"2.0-rc.1"}},false,false},
		{"unknown version",[]Component{{Plugin:"demo"}},false,false},
		{"missing id",[]Component{{Version:"1.0"}},false,true},
		{"whitespace",[]Component{{Plugin:" demo"}},false,true},
		{"duplicate",[]Component{{Plugin:"demo",Version:"1"},{Plugin:"demo",Version:"2"}},false,true},
		{"control",[]Component{{Plugin:"demo\n"}},false,true},
		{"theme",[]Component{{Stylesheet:"demo"}},true,false},
		{"wrong identifier",[]Component{{Plugin:"demo"}},true,true},
	} {
		t.Run(tc.name,func(t *testing.T){
			if err:=validateInventory(tc.items,tc.themes);(err!=nil)!=tc.invalid {
				t.Fatalf("unexpected validation: %v",err)
			}
		})
	}
}

func TestDisplayValue(t *testing.T) {
	for _, input:=range []string{"","  ","\x1b"} {
		if got:=displayValue(input);got!="unknown" {t.Fatalf("unexpected value: %q",got)}
	}
	if got:=displayValue("2.0-rc.1");got!="2.0-rc.1" {t.Fatalf("version changed: %q",got)}
}
