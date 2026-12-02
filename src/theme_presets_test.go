package main

import "testing"

func TestBuiltInThemesAreExactlyFive(t *testing.T) {
	want := []string{"red", "green", "blue", "dark", "white"}
	if len(themeNames) != len(want) {
		t.Fatalf("got %d built-in themes, want %d: %v", len(themeNames), len(want), themeNames)
	}
	for i, name := range want {
		if themeNames[i] != name {
			t.Errorf("themeNames[%d] = %q, want %q", i, themeNames[i], name)
		}
		if _, ok := themes[name]; !ok {
			t.Errorf("theme %q has no palette", name)
		}
		if normTheme(name) != name {
			t.Errorf("normTheme(%q) did not preserve built-in", name)
		}
	}
	if got := normTheme("light"); got != "white" {
		t.Errorf("legacy light theme maps to %q, want white", got)
	}
	if got := normTheme("preset:ruby 01"); got != "dark" {
		t.Errorf("removed preset maps to %q, want dark", got)
	}
	if got := normTheme("custom:personal"); got != "dark" {
		t.Errorf("custom theme maps to %q, want dark", got)
	}
}
