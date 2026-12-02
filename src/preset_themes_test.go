package main

import "testing"

func TestPresetThemes(t *testing.T) {
	if len(presetThemeNames) < 200 || len(presetThemeLabels) != len(presetThemeNames) {
		t.Fatalf("expected 200+ named presets, got %d names and %d labels", len(presetThemeNames), len(presetThemeLabels))
	}
	seen := make(map[string]bool, len(presetThemeNames))
	for i, key := range presetThemeNames {
		if seen[key] { t.Fatalf("duplicate preset key %q", key) }
		seen[key] = true
		if presetThemeLabels[i] == "" { t.Fatalf("preset %q has no label", key) }
		if normTheme(key) != key { t.Fatalf("preset %q is not registered", key) }
		if presetThemeIndex(key) != i { t.Fatalf("preset %q index mismatch", key) }
	}
	if themeIndex(presetThemeNames[0]) != -1 { t.Fatal("preset theme should not select a built-in segmented-control item") }
}
