package main

import (
	"net/url"
	"strings"
)

// reportForExport removes raw query strings and fragments from asset
// references before printing or exporting. Keep the original in-memory
// observations unchanged. Explicit asset version labels remain separate.
func reportForExport(r Report) Report {
	if r.Transport != nil {
		transport := *r.Transport
		page := transport.Page
		if page.Observations != nil {
			page.Observations = append([]Observation{}, page.Observations...)
		}
		for i := range page.Observations {
			o := &page.Observations[i]
			if o.Kind == "metadata" {
				continue
			}
			o.Value = redactReference(o.Value)
			o.URL = redactReference(o.URL)
		}
		transport.Page = page
		r.Transport = &transport
	}
	if r.PluginFingerprinting != nil {
		fingerprints := *r.PluginFingerprinting
		fingerprints.Assets = append([]FingerprintAsset{}, fingerprints.Assets...)
		for i := range fingerprints.Assets {
			fingerprints.Assets[i].URL = redactReference(fingerprints.Assets[i].URL)
		}
		fingerprints.Plugins = append([]PluginDetection{}, fingerprints.Plugins...)
		for i := range fingerprints.Plugins {
			fingerprints.Plugins[i].Evidence = append([]FingerprintEvidence{}, fingerprints.Plugins[i].Evidence...)
			for j := range fingerprints.Plugins[i].Evidence {
				fingerprints.Plugins[i].Evidence[j].Source = redactReference(fingerprints.Plugins[i].Evidence[j].Source)
			}
		}
		r.PluginFingerprinting = &fingerprints
	}
	return r
}

func redactReference(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil {
		if i := strings.IndexAny(raw, "?#"); i >= 0 {
			return raw[:i]
		}
		return raw
	}
	u.RawQuery = ""
	u.ForceQuery = false
	u.Fragment = ""
	u.RawFragment = ""
	u.User = nil
	return u.String()
}
