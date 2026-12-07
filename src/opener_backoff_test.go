package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The website opener must back off after every kind of failed open, honour
// Retry-After, and let Start clear the wait. This runs the real helpers in node.
func TestOpenerBackoffHelpers(t *testing.T) {
	node, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	b, err := os.ReadFile("CapsuleOpener_MENU.js")
	if err != nil {
		t.Fatal(err)
	}
	src := strings.ReplaceAll(string(b), "\r\n", "\n") // Windows checkouts use CRLF
	start := strings.Index(src, "let consecutiveOpenFailures = 0;")
	end := strings.Index(src, "async function doOpen()")
	if start < 0 || end < start {
		t.Fatal("backoff helpers missing from the opener script")
	}
	js := src[start:end] + `
let w = noteOpenFailure(null);
if (w !== 1000) throw new Error('first failure waits 1s, got ' + w);
w = noteOpenFailure(null);
if (w !== 2000) throw new Error('second failure waits 2s, got ' + w);
w = noteOpenFailure('30');
if (w < 30000) throw new Error('Retry-After must be honoured, got ' + w);
for (let i = 0; i < 20; i++) w = noteOpenFailure(null);
if (w !== 64000) throw new Error('backoff must cap at 64s, got ' + w);
if (openBackoffUntil <= Date.now()) throw new Error('deadline not set');
clearOpenBackoff();
if (consecutiveOpenFailures !== 0 || openBackoffUntil !== 0) throw new Error('clear failed');
console.log('ok');`
	out, err := exec.Command(node, "-e", js).CombinedOutput()
	if err != nil || !strings.Contains(string(out), "ok") {
		t.Fatalf("backoff check failed: %v\n%s", err, out)
	}
}

func TestOpenerLoopDoesNotSpinWithoutCapsuleOrAfterFailure(t *testing.T) {
	b, err := os.ReadFile("CapsuleOpener_MENU.js")
	if err != nil {
		t.Fatal(err)
	}
	src := strings.ReplaceAll(string(b), "\r\n", "\n") // Windows checkouts use CRLF
	for _, want := range []string{
		"attempted === false",
		"Date.now() < openBackoffUntil",
		"clearOpenBackoff();\n            resumeAfterRenewal = false;",
		"noteOpenFailure(err && err.retryAfter)",
	} {
		if !strings.Contains(src, want) {
			t.Errorf("opener script lost %q", want)
		}
	}
}

func TestCloudflareBlockPagesAreNotMistakenForExpiredLogins(t *testing.T) {
	for _, body := range []string{
		"<title>Attention Required! | Cloudflare</title>",
		"Sorry, you have been blocked",
		"Cloudflare Ray ID: 8f2a",
		"error code: 1020",
	} {
		if !isChallenge(403, "", []byte(body)) {
			t.Errorf("block page not recognised: %q", body)
		}
	}
	if isChallenge(403, "", []byte(`{"error":"bad token"}`)) {
		t.Error("a plain token error must not count as a Cloudflare block")
	}
	jsBytes, err := os.ReadFile("CapsuleOpener_MENU.js")
	if err != nil {
		t.Fatal(err)
	}
	src := strings.ReplaceAll(string(jsBytes), "\r\n", "\n")
	for _, m := range []string{"attention required", "sorry, you have been blocked", "error code: 1020"} {
		if !strings.Contains(src, m) {
			t.Errorf("website script does not know %q", m)
		}
	}
}
