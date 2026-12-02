package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestWebhookPayloadContainsPullFacts(t *testing.T) {
	payload := webhookPayload("crysticat", openResp{Rarity: "Mystical", Trian: "Crystal Triangulet"}, "Chess")
	b, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	got := string(b)
	for _, want := range []string{`"type":"pull"`, `"username":"crysticat"`, `"rarity":"Mystical"`, `"trian":"Crystal Triangulet"`, `"capsule":"Chess"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("relay payload missing %q: %s", want, got)
		}
	}
}

func TestWebhookPayloadHasFallbackUsernameAndEscapesMentions(t *testing.T) {
	payload := webhookPayload("@everyone", openResp{Rarity: "Mystical", Trian: "Example"}, "OG")
	if payload["username"] != "@ everyone" {
		t.Fatalf("unexpected safe username: %#v", payload["username"])
	}
	payload = webhookPayload("", openResp{Rarity: "Chroma", Trian: "Example"}, "OG")
	if payload["username"] != "Triangulet player" {
		t.Fatalf("unexpected fallback username: %#v", payload["username"])
	}
}

func TestDiscordRelayOnlyAllowsMystical(t *testing.T) {
	if !shouldRelayRarity(openResp{Rarity: "Mystical"}) {
		t.Fatal("Mystical pulls should be sent to Discord")
	}
	for _, rarity := range []string{"Chroma", "Chroma+", "Legendary", "Common", ""} {
		if shouldRelayRarity(openResp{Rarity: rarity}) {
			t.Fatalf("%q should not be sent to Discord", rarity)
		}
	}
}
