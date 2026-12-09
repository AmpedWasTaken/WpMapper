package main

import (
	"net/url"
	"strings"
)

// Association describes attribution of a referenced file, independently of
// the version and activation state WordPress returned for an installed item.
type Association struct {
	State     string `json:"state"`
	Inventory string `json:"inventory,omitempty"`
	Component string `json:"component,omitempty"`
}

type assetDirectory struct{ inventory, directory string }

func correlateInventory(p *PageAnalysis, base *url.URL, r Report) {
	index := make(map[assetDirectory]Association)
	for _, item := range r.Plugins {
		dir, _, hasDir := strings.Cut(item.Plugin, "/")
		// Single-file plugins have no dedicated asset directory.
		if !hasDir {
			continue
		}
		key := assetDirectory{"plugins", dir}
		if _, ok := index[key]; ok {
			index[key] = Association{State: "conflicting", Inventory: "plugins"}
		} else {
			index[key] = Association{State: "inferred", Inventory: "plugins", Component: item.Plugin}
		}
	}
	for _, item := range r.Themes {
		index[assetDirectory{"themes", item.Stylesheet}] = Association{State: "inferred", Inventory: "themes", Component: item.Stylesheet}
	}
	for i := range p.Observations {
		o := &p.Observations[i]
		if o.URL == "" {
			continue
		}
		match, ok := index[localAssetDirectory(o.URL, base)]
		if !ok {
			match = Association{State: "unknown"}
		}
		o.Association = &match
	}
}

func httpsOrigin(u *url.URL) string {
	port := u.Port()
	if port == "" {
		port = "443"
	}
	return strings.ToLower(u.Hostname()) + "|" + port
}

func localAssetDirectory(raw string, base *url.URL) assetDirectory {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || httpsOrigin(u) != httpsOrigin(base) {
		return assetDirectory{}
	}
	// Encoded separators can be interpreted differently by servers. Never
	// use them to link an observation to an inventory identifier.
	path := strings.ToLower(u.EscapedPath())
	if strings.Contains(path, "%2f") || strings.Contains(path, "%5c") {
		return assetDirectory{}
	}
	for _, segment := range strings.Split(u.Path, "/") {
		if segment == "." || segment == ".." {
			return assetDirectory{}
		}
	}
	tail, ok := strings.CutPrefix(u.Path, strings.TrimRight(base.Path, "/")+"/wp-content/")
	if !ok {
		return assetDirectory{}
	}
	parts := strings.SplitN(tail, "/", 3)
	if len(parts) != 3 || parts[1] == "" || parts[2] == "" {
		return assetDirectory{}
	}
	return assetDirectory{parts[0], parts[1]}
}
