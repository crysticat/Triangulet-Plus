package main

import (
	"fmt"
	"strings"
)

// The Settings page fills the content area while UIState.Settings is on.
func (p *painter) viewSettings(r Rect) {
	s, st := p.s, p.st
	if st.ThemeGallery {
		p.viewThemeGallery(r)
		return
	}
	if st.ThemeEdit {
		p.viewThemeEditor(r)
		return
	}
	x, w := r.X+14, r.W-28
	row := func(y int, title string) { p.label(x, r.Y+y, title) }
	soft := func(y int, txt string, c Col) { p.text(Rect{x, r.Y + y, w, 16}, txt, 11, false, c, 0) }

	p.text(Rect{x, r.Y + 8, 200, 22}, "Settings", 16, true, colText, 0)
	p.text(Rect{r.X + r.W - 14 - 200, r.Y + 12, 200, 16}, "version "+appVersion, 11, false, colDim, 2)

	p.toggle("cliptok", Rect{x + 96, r.Y + 8, 190, 22}, "Pick up tokens", s.ClipToken)
	p.button("bmark", Rect{x + 292, r.Y + 8, 86, 22}, "Bookmarklet", colCard, 1, 11)
	p.button("uscript", Rect{x + 384, r.Y + 8, 86, 22}, "Userscript", colCard, 1, 11)

	// theme
	row(40, "THEME")
	sel := themeIndex(s.Theme)
	if strings.HasPrefix(normTheme(s.Theme), "custom:") {
		sel = -1
	}
	p.seg("theme", Rect{x + 70, r.Y + 34, 160, 28}, []string{"Dark", "Light", "Blue"}, sel)
	p.button("themegallery", Rect{x + 236, r.Y + 34, 96, 28}, "200+ themes", colCard, 1, 10)
	p.button("themeedit", Rect{x + 338, r.Y + 34, 80, 28}, "Custom", colCard, 1, 11)
	p.toggle("awake", Rect{x + 424, r.Y + 34, w - 424, 28}, "Awake", s.KeepAwake)

	// updates
	row(76, "UPDATES")
	note := s.UpdateNote
	switch {
	case s.UpdateVer != "":
		note = "Version " + s.UpdateVer + " is available (use the green Update button at the top)"
	case note == "":
		note = "You are on version " + appVersion
	}
	soft(96, note, colMuted)
	p.button("chkupd", Rect{r.X + r.W - 14 - 120, r.Y + 72, 120, 22}, "Check for updates", colCard, 1, 11)
	hw := (w - 8) / 2
	p.toggle("updcheck", Rect{x, r.Y + 116, hw, 26}, "Look for updates", !s.NoUpdateCheck)
	p.toggle("autoupd", Rect{x + hw + 8, r.Y + 116, hw, 26}, "Install by itself (when hidden)", s.AutoUpdate)

	// security
	row(154, "PASSWORD")
	p.toggle("hourly", Rect{x + w - 190, r.Y + 148, 190, 20}, "Hourly summary", s.HourlySummary)
	if s.Protected {
		soft(172, "Saved passwords are encrypted for this PC, so a copied config.json is useless elsewhere.", colGood)
	} else {
		soft(172, "Saved passwords are kept as plain text in config.json on this system. Keep that file private.", colWarn)
	}

	// phone alerts
	row(200, "PHONE ALERTS (ntfy)")
	soft(218, "Install the ntfy app, subscribe to your topic, and rare pulls and warnings arrive on your phone.", colMuted)
	tf := Rect{x, r.Y + 238, 200, 28}
	p.field(tf, "ntfy")
	p.f.Edits["ntfy"] = Rect{tf.X + 9, tf.Y + 6, tf.W - 18, 16}
	p.button("ntfyrand", Rect{tf.X + 208, r.Y + 238, 64, 28}, "Random", colCard, 1, 11)
	p.button("ntfytest", Rect{tf.X + 280, r.Y + 238, 52, 28}, "Test", colCard, 1, 11)
	p.toggle("ntfyon", Rect{tf.X + 340, r.Y + 238, w - 340, 28}, "Send to phone", s.NtfyOn)

	// Website session / saved-login test
	row(268, "WEBSITE SESSION")
	soft(286, "Test the saved login by visiting logout and signing in again.", colMuted)
	p.button("testrelogin", Rect{x, r.Y + 306, 150, 28}, "Test relogin", colAccent, 0, 11)

	// backup
	row(342, "BACKUP")
	soft(360, "Saves your settings, logins and History in one encrypted file (Desktop). Import reads the newest one.", colMuted)
	bf := Rect{x, r.Y + 380, 200, 28}
	p.field(bf, "bpass")
	p.f.Edits["bpass"] = Rect{bf.X + 9, bf.Y + 6, bf.W - 18, 16}
	p.button("bexport", Rect{bf.X + 208, r.Y + 380, 64, 28}, "Export", colAccent, 0, 12)
	p.button("bimport", Rect{bf.X + 280, r.Y + 380, 64, 28}, "Import", colCard, 1, 12)
	p.button("exportdebug", Rect{bf.X + 352, r.Y + 380, w - 352, 28}, "Export debug log", colCard, 1, 11)

	// downtime
	row(412, "DOWNTIME (paused hours, every day)")
	df := Rect{x, r.Y + 430, 300, 26}
	p.field(df, "down")
	p.f.Edits["down"] = Rect{df.X + 9, df.Y + 5, df.W - 18, 16}
	dn := "e.g. 3:20pm-4pm, 2am-2:30am"
	if s.Down {
		dn = "Paused now, resumes at " + s.DownEnd
	}
	p.text(Rect{x + 308, r.Y + 430, w - 308, 26}, dn, 10, false, colDim, 0)

	if m := strings.TrimSpace(st.SetMsg); m != "" {
		p.text(Rect{x, r.Y + 458, w, 16}, m, 11, false, colText, 0)
	}
}

// viewThemeGallery shows 240 built-in colour presets in a compact, paged picker.
func (p *painter) viewThemeGallery(r Rect) {
	x, w := r.X+14, r.W-28
	p.text(Rect{x, r.Y + 8, 280, 22}, "Theme gallery", 16, true, colText, 0)
	p.button("themeback", Rect{r.X + r.W - 14 - 80, r.Y + 6, 80, 26}, "Back", colCard, 1, 12)
	p.button("themecustom", Rect{r.X + r.W - 14 - 188, r.Y + 6, 100, 26}, "Custom themes", colCard, 1, 10)
	p.text(Rect{x, r.Y + 34, w, 16}, "240 presets · choose any colour family and shade", 11, false, colMuted, 0)
	const perPage = 12
	pageCount := (len(presetThemeNames) + perPage - 1) / perPage
	if pageCount < 1 { pageCount = 1 }
	page := maxi(0, mini(p.st.ThemePage, pageCount-1))
	start := page * perPage
	end := mini(start+perPage, len(presetThemeNames))
	active := normTheme(p.s.Theme)
	for i := start; i < end; i++ {
		slot := i - start
		col, row := slot%3, slot/3
		cw := (w - 12) / 3
		rc := Rect{x + col*(cw+6), r.Y + 58 + row*34, cw, 28}
		p.chip("themechoose:"+itoaInt(i), rc, presetThemeLabels[i], active == presetThemeNames[i])
	}
	p.button("themegpage:-1", Rect{x, r.Y + 198, 86, 26}, "Previous", colCard, 1, 11)
	p.text(Rect{x + 92, r.Y + 198, w - 184, 26}, fmt.Sprintf("Page %d of %d · %d–%d of %d", page+1, pageCount, start+1, end, len(presetThemeNames)), 11, false, colMuted, 1)
	p.button("themegpage:1", Rect{x + w - 86, r.Y + 198, 86, 26}, "Next", colCard, 1, 11)
	if m := strings.TrimSpace(p.st.SetMsg); m != "" {
		p.text(Rect{x, r.Y + 232, w, 18}, m, 11, false, colGood, 0)
	}
}

// viewThemeEditor is the "make your own theme" page inside Settings.
func (p *painter) viewThemeEditor(r Rect) {
	s, st := p.s, p.st
	x, w := r.X+14, r.W-28
	p.text(Rect{x, r.Y + 8, 300, 22}, "Custom themes", 16, true, colText, 0)
	p.button("themeback", Rect{r.X + r.W - 14 - 80, r.Y + 6, 80, 26}, "Back", colCard, 1, 12)

	p.label(x, r.Y+40, "SAVED")
	if len(s.CustomThemes) == 0 {
		p.text(Rect{x, r.Y + 58, w, 18}, "None yet. Make one below and press Save.", 11, false, colDim, 0)
	}
	active := normTheme(s.Theme)
	for i, c := range s.CustomThemes {
		cw := 104
		cx, cy := x+(i%5)*(cw+6), r.Y+58+(i/5)*30
		p.chip("tsel:"+c.Name, Rect{cx, cy, cw, 26}, shorten(c.Name, 12), active == customKey(c.Name))
	}

	p.label(x, r.Y+130, "MAKE ONE")
	rows := []struct{ key, label string }{{"tname", "Name"}, {"tbg", "Background"}, {"tcard", "Cards and panels"}, {"tacc", "Accent (buttons)"}, {"ttext", "Text"}}
	for i, rw := range rows {
		y := r.Y + 152 + i*34
		p.text(Rect{x, y, 128, 28}, rw.label, 12, false, colMuted, 0)
		fw := 110
		if i == 0 {
			fw = 200
		}
		fr := Rect{x + 130, y, fw, 28}
		p.field(fr, rw.key)
		p.f.Edits[rw.key] = Rect{fr.X + 9, fr.Y + 6, fr.W - 18, 16}
		if i > 0 {
			sw := Rect{fr.X + fr.W + 8, y, 28, 28}
			c, ok := parseHex(st.ThemeHex[rw.key])
			if !ok {
				c = colDim
			}
			p.c.RoundRect(sw, 7, c)
			p.c.RoundRectStroke(sw, 7, 1, colEdge)
		}
	}
	p.text(Rect{x + 330, r.Y + 152, 190, 16}, "Start from", 11, true, colAccent, 0)
	for i, n := range []string{"Dark", "Light", "Blue"} {
		p.button("tpre:"+itoaInt(i), Rect{x + 330, r.Y + 172 + i*32, 120, 26}, n, colCard, 1, 12)
	}
	p.text(Rect{x + 330, r.Y + 272, 196, 14}, "Colours look like #1a2b3c", 10, false, colDim, 0)
	p.text(Rect{x + 330, r.Y + 286, 196, 14}, "The window updates as you type", 10, false, colDim, 0)

	by := r.Y + 334
	p.button("tsave", Rect{x, by, 110, 30}, "Save", colAccent, 0, 12)
	p.button("tdel", Rect{x + 118, by, 110, 30}, "Delete", colCard, 1, 12)
	if m := strings.TrimSpace(st.SetMsg); m != "" {
		p.text(Rect{x + 240, by, w - 240, 30}, m, 11, false, colText, 0)
	}
}
