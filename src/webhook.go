package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

const discordRelayURL = "https://broken-forest-fa61.adrianromothescratcher.workers.dev"

// webhookPayload contains only pull facts; the Cloudflare Worker formats the
// Discord message and keeps the actual Discord webhook secret server-side.
func webhookPayload(username string, r openResp, capsule string) map[string]any {
	username = strings.TrimSpace(username)
	username = strings.NewReplacer("\\n", "", "\\r", "", "@everyone", "@ everyone", "@here", "@ here").Replace(username)
	if username == "" {
		username = "Triangulet player"
	}
	return map[string]any{
		"type":     "pull",
		"username": username,
		"rarity":   r.Rarity,
		"trian":    r.Trian,
		"capsule":  capsule,
	}
}

func relayPost(payload map[string]any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodPost, discordRelayURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Discord relay returned HTTP %d", resp.StatusCode)
	}
	return nil
}

// webhookText sends a relay test; no Discord webhook URL is stored in the app.
func (h *Hub) webhookText(title, text string) error {
	return relayPost(map[string]any{"type": "test"})
}

// webhook forwards Mystical and Chroma pulls to the private Cloudflare relay.
func (h *Hub) webhook(r openResp, capsule string) {
	if r.Rarity != "Mystical" && r.Rarity != "Chroma" {
		return
	}
	cfg := h.cfg()
	_ = relayPost(webhookPayload(cfg.Username, r, capsule))
}
