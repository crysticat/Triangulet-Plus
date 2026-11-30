package main

import "fmt"

// The tray icon's pop-up: a small flat card instead of the plain Windows menu.

const (
	popW = 264
	popH = 256
)

type PopupState struct {
	Hover string
	Now   float64
	hov   map[string]float64
}

func (ps *PopupState) Step(dt float64) {
	if ps.hov == nil {
		ps.hov = map[string]float64{}
	}
	ps.Now += dt
	for id := range ps.hov {
		want := 0.0
		if id == ps.Hover {
			want = 1
		}
		ps.hov[id] += (want - ps.hov[id]) * 0.45
	}
}

func (ps *PopupState) h(id string) float64 {
	if ps.hov == nil {
		ps.hov = map[string]float64{}
	}
	if _, ok := ps.hov[id]; !ok {
		ps.hov[id] = 0
	}
	return ps.hov[id]
}

func DrawPopup(c *Canvas, _ Snapshot, ps *PopupState) Frame {
	f := Frame{Edits: map[string]Rect{}, MaxScroll: map[string]int{}}
	c.ResetClip()
	c.Gradient(Rect{0, 0, popW, popH}, colPanel, colPanel)
	c.RoundRectStroke(Rect{0, 0, popW, popH}, 12, 1, colEdge)

	c.Image(appLogo(), Rect{14, 14, 34, 34}, 9)
	f.text(Rect{56, 12, 190, 22}, "Triangulet Plus", 15, true, colText, 0)
	f.text(Rect{14, 52, popW - 28, 18}, "Website-based capsule opener", 12, true, colGood, 0)

	card := Rect{12, 78, popW - 24, 34}
	c.RoundRect(card, 8, colCard)
	f.text(Rect{card.X + 10, card.Y, card.W - 20, card.H},
		"Bmincs' original opener runs in the signed-in site.", 10, false, colText, 1)

	btn := func(id string, y int, label string, fill Col) {
		r := Rect{12, y, popW - 24, 34}
		h := ps.h(id)
		c.RoundRect(r, 9, lerpCol(fill, RGB(255, 255, 255), 0.14*h))
		f.text(r, label, 13, true, colText, 1)
		f.hit(r, id)
	}
	btn("browser", 122, "Website / Sign in", colAccent)
	btn("show", 164, "Open app settings", colCardHi)
	btn("quit", 206, "Quit", colCard)
	return f
}
