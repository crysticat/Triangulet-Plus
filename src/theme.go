package main

import (
	"math"
	"strings"
)

// Theme is a complete set of window colours. Three are built in: dark (the original), light and blue.
type Theme struct {
	Bg, Panel, Card, CardHi, Edge, Field Col
	Accent, AccentD, Cyan                Col
	Text, Muted, Dim                     Col
	Good, Bad, BadD, Warn                Col
	Track                                Col // off switch
}

var themeNames = []string{"dark", "light", "blue"}

var themes = map[string]Theme{
	"dark": {
		Bg: RGB(10, 17, 34), Panel: RGB(13, 22, 44), Card: RGB(18, 30, 58), CardHi: RGB(24, 39, 74), Edge: RGB(34, 52, 94), Field: RGB(9, 15, 32),
		Accent: RGB(59, 140, 255), AccentD: RGB(40, 104, 214), Cyan: RGB(92, 225, 255),
		Text: RGB(236, 243, 255), Muted: RGB(140, 160, 204), Dim: RGB(92, 112, 158),
		Good: RGB(66, 214, 132), Bad: RGB(236, 84, 98), BadD: RGB(190, 56, 72), Warn: RGB(255, 196, 92),
		Track: RGB(40, 58, 100),
	},
	"light": {
		Bg: RGB(232, 237, 247), Panel: RGB(243, 246, 252), Card: RGB(255, 255, 255), CardHi: RGB(231, 238, 252), Edge: RGB(203, 213, 234), Field: RGB(247, 249, 253),
		Accent: RGB(37, 108, 224), AccentD: RGB(28, 84, 186), Cyan: RGB(8, 124, 182),
		Text: RGB(22, 32, 58), Muted: RGB(78, 94, 130), Dim: RGB(120, 134, 164),
		Good: RGB(18, 150, 84), Bad: RGB(206, 46, 66), BadD: RGB(186, 38, 58), Warn: RGB(190, 118, 8),
		Track: RGB(178, 190, 214),
	},
	"blue": {
		Bg: RGB(5, 24, 64), Panel: RGB(8, 33, 82), Card: RGB(13, 46, 104), CardHi: RGB(20, 60, 128), Edge: RGB(40, 88, 164), Field: RGB(5, 19, 50),
		Accent: RGB(72, 172, 255), AccentD: RGB(40, 130, 226), Cyan: RGB(126, 236, 255),
		Text: RGB(240, 247, 255), Muted: RGB(152, 188, 235), Dim: RGB(104, 144, 200),
		Good: RGB(72, 220, 140), Bad: RGB(244, 92, 106), BadD: RGB(196, 58, 76), Warn: RGB(255, 200, 96),
		Track: RGB(36, 78, 146),
	},
}


var presetThemeNames []string

func init() {
	registerPresetThemes()
}

func registerPresetThemes() {
	families := []string{"Ruby", "Coral", "Amber", "Lime", "Mint", "Emerald", "Teal", "Cyan", "Sky", "Azure", "Blue", "Indigo", "Violet", "Purple", "Orchid", "Magenta", "Rose", "Crimson", "Copper", "Sand", "Olive", "Forest", "Ocean", "Slate"}
	for familyIndex, family := range families {
		baseHue := float64(familyIndex) * 360 / float64(len(families))
		for variant := 0; variant < 10; variant++ {
			name := family + " " + twoDigits(variant+1)
			light := variant >= 7
			bgHue := math.Mod(baseHue+float64(variant*3), 360)
			accentHue := math.Mod(baseHue+float64(variant*11+18), 360)
			var bg, card, accent, text Col
			if light {
				bg = hslThemeColor(bgHue, 0.24+float64(variant%3)*0.05, 0.94)
				card = hslThemeColor(bgHue, 0.18+float64(variant%2)*0.06, 0.99)
				text = RGB(29, 35, 55)
				accent = hslThemeColor(accentHue, 0.72, 0.42+float64(variant%2)*0.05)
			} else {
				bg = hslThemeColor(bgHue, 0.42, 0.09+float64(variant%4)*0.025)
				card = hslThemeColor(bgHue, 0.40, 0.15+float64(variant%3)*0.025)
				text = RGB(239, 244, 255)
				accent = hslThemeColor(accentHue, 0.78, 0.56+float64(variant%3)*0.04)
			}
			key := "preset:" + strings.ToLower(name)
			themes[key] = deriveTheme(bg, card, accent, text)
			presetThemeNames = append(presetThemeNames, name)
		}
	}
}

func twoDigits(n int) string {
	if n < 10 {
		return "0" + string(rune('0'+n))
	}
	return string(rune('0'+n/10)) + string(rune('0'+n%10))
}

func hslThemeColor(h, s, l float64) Col {
	h = math.Mod(h, 360) / 360
	var r, g, b float64
	if s == 0 {
		r, g, b = l, l, l
	} else {
		q := l * (1 + s)
		if l >= 0.5 {
			q = l + s - l*s
		}
		p := 2*l - q
		channel := func(t float64) float64 {
			if t < 0 { t += 1 }
			if t > 1 { t -= 1 }
			if t < 1.0/6.0 { return p + (q-p)*6*t }
			if t < 0.5 { return q }
			if t < 2.0/3.0 { return p + (q-p)*(2.0/3.0-t)*6 }
			return p
		}
		r, g, b = channel(h+1.0/3.0), channel(h), channel(h-1.0/3.0)
	}
	return RGB(uint8(r*255+0.5), uint8(g*255+0.5), uint8(b*255+0.5))
}

var colTrack = themes["dark"].Track

// curTheme is the name of the theme that is applied right now.
var curTheme = "dark"

func normTheme(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	themesMu.RLock()
	_, ok := themes[name]
	themesMu.RUnlock()
	if ok {
		return name
	}
	return "dark"
}

func themeIndex(name string) int {
	name = normTheme(name)
	for i, n := range themeNames {
		if n == name {
			return i
		}
	}
	return 0
}

// applyTheme switches every colour the painter uses.
func applyTheme(name string) {
	curTheme = normTheme(name)
	themesMu.RLock()
	t := themes[curTheme]
	themesMu.RUnlock()
	colBg, colPanel, colCard, colCardHi, colEdge, colField = t.Bg, t.Panel, t.Card, t.CardHi, t.Edge, t.Field
	colAccent, colAccentD, colCyan = t.Accent, t.AccentD, t.Cyan
	colText, colMuted, colDim = t.Text, t.Muted, t.Dim
	colGood, colBad, colBadD, colWarn = t.Good, t.Bad, t.BadD, t.Warn
	colTrack = t.Track
}

// colorRef converts a colour to a Windows COLORREF (0x00BBGGRR).
func colorRef(c Col) uintptr { return uintptr(c.R) | uintptr(c.G)<<8 | uintptr(c.B)<<16 }
