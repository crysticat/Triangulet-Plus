package main

import (
	"fmt"
	"math"
	"strings"
	"sync"
)

var presetThemeNames []string
var presetThemeLabels []string
var presetThemeOnce sync.Once

var presetThemeFamilies = []string{
	"Crimson", "Rose", "Coral", "Orange", "Amber", "Gold",
	"Lime", "Green", "Mint", "Teal", "Aqua", "Cyan",
	"Sky", "Blue", "Indigo", "Violet", "Purple", "Magenta",
	"Berry", "Slate", "Graphite", "Cocoa", "Sand", "Ice",
}

func init() { ensurePresetThemes() }

func ensurePresetThemes() {
	presetThemeOnce.Do(registerPresetThemes)
}

func registerPresetThemes() {
	presetThemeNames = make([]string, 0, len(presetThemeFamilies)*10)
	presetThemeLabels = make([]string, 0, len(presetThemeFamilies)*10)
	themesMu.Lock()
	defer themesMu.Unlock()
	for familyIndex, family := range presetThemeFamilies {
		hue := float64(familyIndex) * 360 / float64(len(presetThemeFamilies))
		slug := strings.ToLower(family)
		for variant := 0; variant < 10; variant++ {
			dark := variant < 5
			shade := variant
			if !dark { shade -= 5 }
			var bg, card, accent, text Col
			if dark {
				bg = presetHSL(hue, 0.28+float64(shade)*0.035, 0.055+float64(shade)*0.027)
				card = presetHSL(hue, 0.30+float64(shade)*0.035, 0.095+float64(shade)*0.027)
				accent = presetHSL(hue, 0.78, 0.56+float64(shade)*0.035)
				text = RGB(245, 247, 255)
			} else {
				bg = presetHSL(hue, 0.20, 0.97-float64(shade)*0.035)
				card = presetHSL(hue, 0.16, 0.99-float64(shade)*0.025)
				accent = presetHSL(hue, 0.72, 0.40+float64(shade)*0.035)
				text = RGB(28, 32, 46)
			}
			key := fmt.Sprintf("preset:%s-%s-%02d", slug, map[bool]string{true: "night", false: "day"}[dark], shade+1)
			label := fmt.Sprintf("%s %s %d", family, map[bool]string{true: "Night", false: "Day"}[dark], shade+1)
			presetThemeNames = append(presetThemeNames, key)
			presetThemeLabels = append(presetThemeLabels, label)
			themes[key] = deriveTheme(bg, card, accent, text)
		}
	}
}

func presetHSL(h, s, l float64) Col {
	h = math.Mod(h, 360)
	if h < 0 { h += 360 }
	s, l = clampf(s, 0, 1), clampf(l, 0, 1)
	c := (1-math.Abs(2*l-1))*s
	x := c*(1-math.Abs(math.Mod(h/60, 2)-1))
	m := l-c/2
	var r,g,b float64
	switch {
	case h < 60: r,g = c,x
	case h < 120: r,g = x,c
	case h < 180: g,b = c,x
	case h < 240: g,b = x,c
	case h < 300: r,b = x,c
	default: r,b = c,x
	}
	toByte := func(v float64) uint8 { return uint8(math.Round(clampf((v+m)*255, 0, 255))) }
	return RGB(toByte(r),toByte(g),toByte(b))
}

func presetThemeIndex(key string) int {
	for i, name := range presetThemeNames { if name == key { return i } }
	return -1
}
