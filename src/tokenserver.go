package main

import (
	_ "embed"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
)

// tokenPort is where Triangulet Plus listens (127.0.0.1 only) for the token sender userscript.
const tokenPort = "8766"

//go:embed token.user.js
var userscriptJS string

// tokenHandler takes a token POSTed by the userscript running on the site's own page. Only
// pages from the site's origin are accepted: a browser sets Origin itself and a web page
// cannot fake it, so other sites cannot push a token in.
func (h *Hub) tokenHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if !h.siteOrigin(origin) {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Private-Network", "true")
		w.Header().Set("Vary", "Origin")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.Method != http.MethodPost || r.URL.Path != "/token" {
			http.NotFound(w, r)
			return
		}
		if h.cfg().NoClipToken {
			http.Error(w, "turned off", http.StatusServiceUnavailable)
			return
		}
		b, _ := io.ReadAll(io.LimitReader(r.Body, 4096))
		tok, err := cleanToken(string(b))
		if err != nil {
			http.Error(w, "not a token", http.StatusBadRequest)
			return
		}
		if tok != h.primary.tokenValue() {
			if _, err := h.PasteToken(tok); err != nil {
				http.Error(w, "not a token", http.StatusBadRequest)
				return
			}
			h.alert("info", "Token received", "Your browser sent a fresh login token. Opening can continue.")
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func (h *Hub) siteOrigin(origin string) bool {
	if origin == "" {
		return false
	}
	u, err := url.Parse(h.cfg().BaseURL)
	if err != nil || u.Host == "" {
		return false
	}
	return strings.EqualFold(origin, u.Scheme+"://"+u.Host)
}

// serveTokens listens on 127.0.0.1 only. If the port is busy (a second copy is running) it just stays quiet.
func (h *Hub) serveTokens() {
	ln, err := net.Listen("tcp", "127.0.0.1:"+tokenPort)
	if err != nil {
		return
	}
	go func() {
		<-h.quit
		ln.Close()
	}()
	_ = http.Serve(ln, h.tokenHandler())
}
