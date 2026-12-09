package main

import (
	"encoding/json"
	"strings"
)

// The optional administrator field is isolated from identity verification.
// Each collection can fail validation independently of the standard inventory.
func (r *Report) addExtendedInventory(raw json.RawMessage, source string) {
	if len(raw) == 0 || string(raw) == "null" {
		return
	}
	var groups map[string]json.RawMessage
	if err := json.Unmarshal(raw, &groups); err != nil {
		r.Limitations = append(r.Limitations, "Extended plugin inventory was invalid.")
		return
	}
	for _, group := range []struct {
		name string
		dest *[]Component
	}{
		{"must_use_plugins", &r.MustUsePlugins}, {"drop_ins", &r.DropIns},
	} {
		items, ok := specialPluginFiles(groups[group.name])
		if !ok {
			r.Limitations = append(r.Limitations, "Extended inventory unavailable or invalid: "+group.name+".")
			continue
		}
		*group.dest = confirmedInventory(items)
		r.InventorySources[group.name] = source
		r.Coverage = append(r.Coverage, group.name)
	}
}

func specialPluginFiles(raw json.RawMessage) ([]Component, bool) {
	var files []struct {
		Plugin  string
		Version string
	}
	if json.Unmarshal(raw, &files) != nil || files == nil {
		return nil, false
	}
	items := make([]Component, 0, len(files))
	for _, f := range files {
		if strings.ContainsAny(f.Plugin, "/\\") || !strings.HasSuffix(f.Plugin, ".php") {
			return nil, false
		}
		items = append(items, Component{Plugin: f.Plugin, Version: f.Version})
	}
	return items, validateInventory(items, false) == nil
}
