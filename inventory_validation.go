package main

import (
	"errors"
	"strings"
)

// validateInventory checks the integrity of records returned by the
// authenticated administrative API. Invalid inventories are not treated
// as empty or complete inventories.
func validateInventory(items []Component, themes bool) error {
	if items == nil {
		return errors.New("missing inventory array")
	}
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		id := item.Plugin
		if themes {
			id = item.Stylesheet
		}
		if id == "" || strings.TrimSpace(id) != id || safe(id) != id {
			return errors.New("invalid component identifier")
		}
		if _, exists := seen[id]; exists {
			return errors.New("duplicate component identifier")
		}
		seen[id] = struct{}{}
	}
	return nil
}

func displayValue(value string) string {
	value = safe(value)
	if strings.TrimSpace(value) == "" {
		return "unknown"
	}
	return value
}

func fieldState(s string) string {
	if strings.TrimSpace(s) == "" {
		return "unknown"
	}
	if strings.TrimSpace(s) != s || safe(s) != s {
		return "invalid"
	}
	return "confirmed"
}

func confirmedInventory(items []Component) []Component {
	for i := range items {
		items[i].IdentityState = "confirmed"
		items[i].VersionState = fieldState(items[i].Version)
		items[i].StatusState = fieldState(items[i].Status)
	}
	return items
}
