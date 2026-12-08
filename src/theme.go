package main

import "strings"

// Theme is the complete palette used by the desktop and dashboard.
type Theme struct {
	Bg, Panel, Card, CardHi, Edge, Field Col
	Accent, AccentD, Cyan                Col
	Text, Muted, Dim                     Col
	Good, Bad, BadD, Warn                Col
	Track                                Col
}

// These are the only built-in themes shown in Settings.
var themeNames = []string{"red", "green", "blue", "dark", "white"}

var themes = map[string]Theme{
	"red": {
		Bg: RGB(34, 10, 20), Panel: RGB(46, 13, 27), Card: RGB(61, 18, 35), CardHi: RGB(78, 25, 44), Edge: RGB(112, 39, 59), Field: RGB(27, 8, 17),
		Accent: RGB(255, 72, 92), AccentD: RGB(200, 44, 66), Cyan: RGB(255, 157, 170),
		Text: RGB(255, 239, 242), Muted: RGB(220, 151, 164), Dim: RGB(151, 94, 108),
		Good: RGB(66, 214, 132), Bad: RGB(236, 84, 98), BadD: RGB(190, 56, 72), Warn: RGB(255, 196, 92), Track: RGB(99, 39, 58),
	},
	"green": {
		Bg: RGB(9, 30, 22), Panel: RGB(12, 41, 29), Card: RGB(17, 54, 38), CardHi: RGB(24, 70, 49), Edge: RGB(37, 99, 68), Field: RGB(6, 24, 17),
		Accent: RGB(44, 222, 118), AccentD: RGB(26, 164, 84), Cyan: RGB(125, 245, 180),
		Text: RGB(237, 255, 245), Muted: RGB(145, 207, 171), Dim: RGB(91, 148, 116),
		Good: RGB(66, 214, 132), Bad: RGB(236, 84, 98), BadD: RGB(190, 56, 72), Warn: RGB(255, 196, 92), Track: RGB(34, 85, 58),
	},
	"blue": {
		Bg: RGB(5, 24, 64), Panel: RGB(8, 33, 82), Card: RGB(13, 46, 104), CardHi: RGB(20, 60, 128), Edge: RGB(40, 88, 164), Field: RGB(5, 19, 50),
		Accent: RGB(64, 180, 255), AccentD: RGB(32, 138, 236), Cyan: RGB(126, 236, 255),
		Text: RGB(240, 247, 255), Muted: RGB(152, 188, 235), Dim: RGB(104, 144, 200),
		Good: RGB(72, 220, 140), Bad: RGB(244, 92, 106), BadD: RGB(196, 58, 76), Warn: RGB(255, 200, 96), Track: RGB(36, 78, 146),
	},
	"dark": {
		Bg: RGB(10, 17, 34), Panel: RGB(13, 22, 44), Card: RGB(18, 30, 58), CardHi: RGB(24, 39, 74), Edge: RGB(34, 52, 94), Field: RGB(9, 15, 32),
		Accent: RGB(52, 152, 255), AccentD: RGB(30, 112, 226), Cyan: RGB(92, 225, 255),
		Text: RGB(236, 243, 255), Muted: RGB(140, 160, 204), Dim: RGB(92, 112, 158),
		Good: RGB(66, 214, 132), Bad: RGB(236, 84, 98), BadD: RGB(190, 56, 72), Warn: RGB(255, 196, 92), Track: RGB(40, 58, 100),
	},
	"white": {
		Bg: RGB(248, 250, 255), Panel: RGB(243, 246, 252), Card: RGB(255, 255, 255), CardHi: RGB(231, 238, 252), Edge: RGB(203, 213, 234), Field: RGB(247, 249, 253),
		Accent: RGB(37, 108, 224), AccentD: RGB(28, 84, 186), Cyan: RGB(8, 124, 182),
		Text: RGB(22, 32, 58), Muted: RGB(78, 94, 130), Dim: RGB(120, 134, 164),
		Good: RGB(18, 150, 84), Bad: RGB(206, 46, 66), BadD: RGB(186, 38, 58), Warn: RGB(190, 118, 8), Track: RGB(178, 190, 214),
	},
}

var colTrack = themes["dark"].Track
var curTheme = "dark"

func normTheme(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	// Existing v77 configs used "light"; keep that selection as the new white theme.
	if name == "light" {
		return "white"
	}
	for _, builtin := range themeNames {
		if name == builtin {
			return name
		}
	}
	// A custom theme is valid only while it is registered from the saved config.
	// Check the map under its dedicated lock so deleted or malformed names still
	// fall back safely without racing registerCustom.
	if strings.HasPrefix(name, "custom:") {
		themesMu.RLock()
		_, exists := themes[name]
		themesMu.RUnlock()
		if exists {
			return name
		}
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
	return 3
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
