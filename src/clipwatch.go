package main

import (
	"strings"
	"time"
)

// bookmarkletJS is the one-click helper: save it as a browser bookmark, click it on the
// logged-in site, and it copies the token. The app then picks the token up from the clipboard.
const bookmarkletJS = `javascript:(function(){var t=window.triangulet&&window.triangulet.tokenraw;if(!t){alert('Log in on the site first');return}var d=function(){alert('Token copied. Triangulet Plus will pick it up.')};if(navigator.clipboard&&navigator.clipboard.writeText){navigator.clipboard.writeText(t).then(d,function(){prompt('Copy this token:',t)})}else{prompt('Copy this token:',t)}})();`

// tokenFromClip returns the token when the whole clipboard text is one (and nothing else).
func tokenFromClip(txt string) (string, bool) {
	txt = strings.TrimSpace(txt)
	if txt == "" || len(txt) > 2048 || strings.ContainsAny(txt, "\r\n") {
		return "", false
	}
	tok, err := cleanToken(txt)
	if err != nil || tok != txt && strings.Trim(txt, "'\"` ") != tok {
		return "", false
	}
	return tok, true
}

// watchClipboard picks up a token the moment it is copied. It only ever acts on text that is
// exactly a token, and does nothing with anything else on the clipboard.
func (h *Hub) watchClipboard(read func() string) {
	last := ""
	for {
		select {
		case <-h.quit:
			return
		case <-time.After(1500 * time.Millisecond):
		}
		if h.cfg().NoClipToken {
			continue
		}
		txt := read()
		if txt == last {
			continue
		}
		last = txt
		tok, ok := tokenFromClip(txt)
		if !ok || tok == h.primary.tokenValue() {
			continue
		}
		if _, err := h.PasteToken(tok); err == nil {
			h.alert("info", "Token picked up", "Copied from your clipboard. Opening can continue.")
		}
	}
}
