package main

import "testing"

func TestBuiltInThemes(t *testing.T) {
	want := []string{"red", "green", "blue", "dark", "white", "blooket", "blocky", "sunset", "galaxy", "candy"}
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

func TestThemeLabelsMatchNamesAndDarkStaysFourth(t *testing.T) {
	if len(themeLabels) != len(themeNames) {
		t.Fatalf("%d labels for %d themes", len(themeLabels), len(themeNames))
	}
	if themeNames[3] != "dark" || themeIndex("nonsense") != 3 {
		t.Errorf("dark must stay at index 3 for the fallback")
	}
	for i := range themeNames {
		if selIn(i, 0, 5) >= 0 && selIn(i, 5, 10) >= 0 {
			t.Errorf("theme %d is highlighted in both rows", i)
		}
		th := themes[themeNames[i]]
		if th.Text == th.Bg || th.Accent == th.Card || th.Bg == th.Card {
			t.Errorf("theme %q has colours that blend together", themeNames[i])
		}
	}
}
