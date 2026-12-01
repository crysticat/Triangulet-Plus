package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWebhookPayloadIncludesUsernameAndRarity(t *testing.T) {
	payload := webhookPayload("crysticat", openResp{Rarity: "Mystical", Trian: "Crystal Triangulet"}, "Chess")
	b, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	for _, want := range []string{"**crysticat** just pulled a **Mystical**!", "Crystal Triangulet", "Chess", "Mystical pulled!"} {
		if !strings.Contains(got, want) {
			t.Fatalf("webhook payload missing %q: %s", want, got)
		}
	}
}

func TestWebhookPayloadHasFallbackUsername(t *testing.T) {
	payload := webhookPayload("", openResp{Rarity: "Chroma", Trian: "Example"}, "OG")
	if payload["content"] != "**Triangulet player** just pulled a **Chroma**!" {
		t.Fatalf("unexpected webhook content: %#v", payload["content"])
	}
}

func TestValidDiscordWebhook(t *testing.T) {
	good := "https://discord.com/api/webhooks/123456789012345678/abcdefghijklmnopqrstuvwxyz"
	if !validDiscordWebhook(good) {
		t.Fatal("valid Discord webhook rejected")
	}
	for _, bad := range []string{
		"http://discord.com/api/webhooks/123456789012345678/token",
		"https://example.com/api/webhooks/123456789012345678/token",
		"https://discord.com.evil.example/api/webhooks/123456789012345678/token",
		"https://discord.com/not-a-webhook",
	} {
		if validDiscordWebhook(bad) {
			t.Fatalf("accepted invalid webhook: %s", bad)
		}
	}
}
