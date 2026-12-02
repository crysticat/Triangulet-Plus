package main

import (
	"strings"
	"testing"
)

func TestPresetThemesCountAndLookup(t *testing.T) {
	if len(presetThemeNames) < 200 {
		t.Fatalf("expected at least 200 preset themes, got %d", len(presetThemeNames))
	}
	for _, name := range presetThemeNames {
		key := "preset:" + strings.ToLower(name)
		if _, ok := themes[key]; !ok {
			t.Errorf("preset theme %q was not registered", name)
		}
		if got := normTheme(key); got != key {
			t.Errorf("normTheme(%q) = %q, want %q", key, got, key)
		}
	}
}
