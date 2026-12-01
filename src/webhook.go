package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// webhookPayload creates the Discord post for a rare pull. The webhook URL is
// kept in the user's local config and is never embedded in the app or release.
func webhookPayload(username string, r openResp, capsule string) map[string]any {
	username = strings.TrimSpace(username)
	username = strings.NewReplacer("\n", "", "\r", "", "@everyone", "@ everyone", "@here", "@ here").Replace(username)
	if username == "" {
		username = "Triangulet player"
	}
	content := fmt.Sprintf("**%s** just pulled a **%s**!", username, r.Rarity)
	details := fmt.Sprintf("**%s** from the **%s** capsule", r.Trian, capsule)
	color := map[string]int{"Mystical": 0xFF64BE, "Chroma": 0x50F0E6}[r.Rarity]
	return map[string]any{
		"username": "Triangulet Plus",
		"content":  content,
		"embeds": []map[string]any{{
			"title":       r.Rarity + " pulled!",
			"description": details,
			"color":       color,
		}},
	}
}

func validDiscordWebhook(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host != "discord.com" && host != "discordapp.com" {
		return false
	}
	return strings.HasPrefix(u.Path, "/api/webhooks/") && len(strings.Trim(strings.TrimPrefix(u.Path, "/api/webhooks/"), "/")) > 10
}

// webhookText posts a plain message (an embed with a title and text) to the Discord webhook, if one is set.
func (h *Hub) webhookText(title, text string) error {
	cfg := h.cfg()
	if !validDiscordWebhook(cfg.WebhookURL) {
		return fmt.Errorf("paste a valid Discord webhook URL first")
	}
	body, err := json.Marshal(map[string]any{
		"username": "Triangulet Plus",
		"embeds":   []map[string]any{{"title": title, "description": text, "color": 0x3B8CFF}},
	})
	if err != nil {
		return err
	}
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Post(cfg.WebhookURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("Discord webhook returned HTTP %d", resp.StatusCode)
	}
	return nil
}

// webhook posts Chroma-or-better pulls to the user's configured Discord webhook.
func (h *Hub) webhook(r openResp, capsule string) {
	cfg := h.cfg()
	if !validDiscordWebhook(cfg.WebhookURL) {
		return
	}
	body, err := json.Marshal(webhookPayload(cfg.Username, r, capsule))
	if err != nil {
		return
	}
	resp, err := (&http.Client{Timeout: 10 * time.Second}).Post(cfg.WebhookURL, "application/json", bytes.NewReader(body))
	if err != nil {
		return
	}
	resp.Body.Close()
}
