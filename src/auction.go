package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
)

// AddAuction lists trians on the auction with the same request the site's button sends:
// POST /api/addauction {trian, startbid, amount[, payout]}. The site may want numbers or
// strings, so numbers are tried first and strings if that is refused.
func (a *App) AddAuction(trian string, amount, startBid, payout int) error {
	if strings.TrimSpace(trian) == "" {
		return errors.New("pick a trian first")
	}
	if amount < 1 {
		return errors.New("the amount must be at least 1")
	}
	if startBid < 0 {
		return errors.New("the starting bid can't be negative")
	}
	build := func(asString bool) []byte {
		v := func(n int) any {
			if asString {
				return fmt.Sprint(n)
			}
			return n
		}
		m := map[string]any{"trian": trian, "startbid": v(startBid), "amount": v(amount)}
		if payout > 0 {
			m["payout"] = v(payout)
		}
		b, _ := json.Marshal(m)
		return b
	}
	var last error
	for _, asString := range []bool{false, true} {
		resp, err := a.do("POST", "/api/addauction", build(asString))
		if err != nil {
			return err
		}
		raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		if isAuthFailure(resp.StatusCode, raw) {
			return authError{resp.StatusCode}
		}
		msg := auctionReply(raw)
		if resp.StatusCode >= 200 && resp.StatusCode < 300 && !looksFailed(msg) {
			return nil
		}
		last = fmt.Errorf("%s", firstNonEmpty(msg, fmt.Sprintf("HTTP %d", resp.StatusCode)))
	}
	return last
}

func firstNonEmpty(a ...string) string {
	for _, s := range a {
		if s != "" {
			return s
		}
	}
	return ""
}

func auctionReply(raw []byte) string {
	var m map[string]any
	if json.Unmarshal(raw, &m) == nil {
		for _, k := range []string{"error", "message", "msg"} {
			if s, ok := m[k].(string); ok && s != "" {
				return s
			}
		}
		return ""
	}
	return strings.TrimSpace(string(raw))
}

func looksFailed(msg string) bool {
	l := strings.ToLower(msg)
	for _, w := range []string{"error", "invalid", "not enough", "don't", "do not", "cannot", "can't", "fail", "must", "unauthorized"} {
		if strings.Contains(l, w) {
			return true
		}
	}
	return false
}

// StartAuction runs AddAuction in the background and leaves the result in the snapshot.
func (h *Hub) StartAuction(trian string, amount, startBid, payout int) {
	h.mu.Lock()
	if h.aucBusy {
		h.mu.Unlock()
		return
	}
	h.aucBusy = true
	h.aucMsg = "Listing..."
	h.mu.Unlock()
	go func() {
		err := h.primary.AddAuction(trian, amount, startBid, payout)
		msg := fmt.Sprintf("Listed %dx %s", amount, trian)
		if err != nil {
			msg = "Failed: " + err.Error()
		} else {
			_ = h.primary.SyncInventory()
		}
		h.mu.Lock()
		h.aucMsg, h.aucBusy = msg, false
		h.mu.Unlock()
	}()
}

// Login saves the credentials, logs in (retrying if no token comes back), loads capsules and inventory.
func (h *Hub) Login(user, pass string) { h.loginThen(user, pass, nil) }

func (h *Hub) loginThen(user, pass string, after func()) {
	p := h.primary
	if err := p.SetCredentials(user, pass); err != nil {
		p.mu.Lock()
		p.info = err.Error()
		p.mu.Unlock()
		return
	}
	user = strings.TrimSpace(user)
	h.update(func(c *Config) { c.Accounts = upsertAccount(c.Accounts, user, pass) })
	p.mu.Lock()
	p.info = "Logging in..."
	p.wrongLogin = false
	p.mu.Unlock()
	h.mu.Lock()
	ws := append([]*App(nil), h.workers...)
	h.mu.Unlock()
	for _, w := range ws[1:] { // other workers log in again with the new details
		w.mu.Lock()
		w.cfg.Token = ""
		w.wrongLogin = false
		w.mu.Unlock()
	}
	h.bg(func() {
		if err := p.LoginRetry(func() bool {
			select {
			case <-h.quit:
				return true
			default:
				return false
			}
		}); err == nil {
			_ = p.LoadCapsules()
			_ = p.SyncInventory()
			h.sync()
			if after != nil {
				after()
			}
		}
	})
}

// Refresh reloads the capsule list and the inventory.
func (h *Hub) Refresh() {
	p := h.primary
	if ok, wait := retryCloudflareForManualRefresh(); !ok {
		msg := fmt.Sprintf("Cloudflare retry is rate-limited; wait %s before trying Refresh again.", wait.Round(time.Second))
		p.setNotice(msg)
		p.logf("manual Cloudflare retry rate-limited; wait %s", wait.Round(time.Second))
		return
	}
	p.logf("manual refresh requested")
	go func() {
		if !browserSessionAvailable() {
			if err := p.EnsureToken(); err != nil {
				return
			}
		}
		if p.hasToken() || browserSessionAvailable() {
			loadErr := p.LoadCapsules()
			syncErr := p.SyncInventory()
			if loadErr == nil && syncErr == nil {
				h.mu.Lock()
				ws := append([]*App(nil), h.workers...)
				h.mu.Unlock()
				for _, w := range ws {
					w.mu.Lock()
					w.wrongLogin = false
					w.mu.Unlock()
				}
				h.sync()
			}
		}
	}()
}

// PasteToken uses a token copied from the website (when automatic login is blocked) and
// gives it to every worker.
func (h *Hub) PasteToken(text string) (string, error) {
	h.primary.logf("manual token paste: clipboard text received (%d characters; token value redacted)", len(text))
	desc, err := h.primary.SetToken(text)
	if err != nil {
		h.primary.logf("manual token paste rejected: %v", err)
		return "", err
	}
	h.primary.logf("manual token accepted and saved: %s", desc)
	h.mu.Lock()
	ws := append([]*App(nil), h.workers...)
	h.mu.Unlock()
	tok := h.primary.tokenValue()
	for _, w := range ws[1:] {
		w.mu.Lock()
		w.setTokenLocked(tok)
		w.wrongLogin = false
		w.mu.Unlock()
	}
	h.bg(func() {
		if err := h.primary.LoadCapsules(); err != nil {
			h.primary.logf("manual token: capsule list load failed: %v", err)
		} else {
			h.primary.logf("manual token: capsule list loaded successfully")
		}
		if err := h.primary.SyncInventory(); err != nil {
			h.primary.logf("manual token: inventory sync failed: %v", err)
		} else {
			h.primary.logf("manual token: inventory sync completed")
		}
		h.sync()
	})
	return desc, nil
}
