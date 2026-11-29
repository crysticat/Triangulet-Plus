package main

import (
	"errors"
	"net/http"
	"os"
	"strings"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func resetCloudflareGate() {
	cloudflareGate.Lock()
	cloudflareGate.until = time.Time{}
	cloudflareGate.detectedAt = time.Time{}
	cloudflareGate.lastManualRetry = time.Time{}
	cloudflareGate.status = 0
	cloudflareGate.endpoint = ""
	cloudflareGate.Unlock()
}

func TestCloudflareCircuitBreakerPausesRequests(t *testing.T) {
	resetCloudflareGate()
	defer resetCloudflareGate()

	var requests int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&requests, 1)
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("<html><title>Just a moment...</title><div id='cf-chl'>challenge-platform</div></html>"))
	}))
	defer srv.Close()

	a := NewApp(t.TempDir())
	a.cfg.BaseURL = srv.URL
	a.cfg.Token = testJWT

	err := a.LoadCapsules()
	var blocked blockedError
	if !errors.As(err, &blocked) {
		t.Fatalf("first request error = %v, want blockedError", err)
	}
	if got := atomic.LoadInt64(&requests); got != 1 {
		t.Fatalf("requests after challenge = %d, want 1", got)
	}

	err = a.SyncInventory()
	if !errors.As(err, &blocked) {
		t.Fatalf("second request error = %v, want blockedError", err)
	}
	if got := atomic.LoadInt64(&requests); got != 1 {
		t.Fatalf("request count after circuit opened = %d, want 1", got)
	}
	if !cloudflarePaused() {
		t.Fatal("expected shared Cloudflare gate to be paused")
	}
}

func TestCloudflareDetectorRecognizesAlternateChallengeText(t *testing.T) {
	if !isChallenge(http.StatusForbidden, "", []byte("<html><title>Checking your browser</title></html>")) {
		t.Fatal("expected alternate Cloudflare challenge text to be detected")
	}
	if isChallenge(http.StatusForbidden, "", []byte("invalid username or password")) {
		t.Fatal("ordinary authorization error must not be treated as a Cloudflare challenge")
	}
}

func TestInventoryChallengeOpensSharedGate(t *testing.T) {
	resetCloudflareGate()
	defer resetCloudflareGate()

	var requests int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		atomic.AddInt64(&requests, 1)
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte("<html><title>Checking your browser</title></html>"))
	}))
	defer srv.Close()

	a := NewApp(t.TempDir())
	a.cfg.BaseURL = srv.URL
	a.cfg.Token = testJWT

	err := a.SyncInventory()
	var blocked blockedError
	if !errors.As(err, &blocked) {
		t.Fatalf("inventory error = %v, want blockedError", err)
	}
	if got := atomic.LoadInt64(&requests); got != 1 {
		t.Fatalf("request count = %d, want 1", got)
	}
	if err := a.SyncInventory(); !errors.As(err, &blocked) {
		t.Fatalf("second inventory error = %v, want blockedError", err)
	}
	if got := atomic.LoadInt64(&requests); got != 1 {
		t.Fatalf("request count after gate = %d, want 1", got)
	}
}

func TestManualRefreshRetryClearsGateAndThrottlesRepeatChallenge(t *testing.T) {
	resetCloudflareGate()
	defer resetCloudflareGate()

	cloudflareGate.Lock()
	cloudflareGate.until = time.Now().Add(cloudflareCooldown)
	cloudflareGate.detectedAt = time.Now()
	cloudflareGate.status = http.StatusForbidden
	cloudflareGate.endpoint = "GET /data/trians"
	cloudflareGate.Unlock()

	ok, wait := retryCloudflareForManualRefresh()
	if !ok || wait != 0 {
		t.Fatalf("manual retry = (%v, %s), want allowed", ok, wait)
	}
	if cloudflarePaused() {
		t.Fatal("manual refresh should release the gate for its next request")
	}

	cloudflareGate.Lock()
	cloudflareGate.until = time.Now().Add(cloudflareCooldown)
	cloudflareGate.Unlock()
	ok, wait = retryCloudflareForManualRefresh()
	if ok || wait <= 0 {
		t.Fatalf("second retry = (%v, %s), want a short rate limit", ok, wait)
	}
}

func TestSupportReportIncludesCloudflareDetailsAndRedactsSecrets(t *testing.T) {
	resetCloudflareGate()
	defer resetCloudflareGate()

	now := time.Now()
	cloudflareGate.Lock()
	cloudflareGate.until = now.Add(10 * time.Minute)
	cloudflareGate.detectedAt = now
	cloudflareGate.status = http.StatusForbidden
	cloudflareGate.endpoint = "GET /data/trians"
	cloudflareGate.Unlock()

	report := Diagnostics(Snapshot{Notice: "Cloudflare returned a browser verification page"})
	for _, want := range []string{"challengeDetected=true", "httpStatus=403", "GET /data/trians", "requestsPaused=true", "Cloudflare returned a browser verification page"} {
		if !strings.Contains(report, want) {
			t.Fatalf("support report missing %q:\n%s", want, report)
		}
	}

	path := t.TempDir() + "/opener.log"
	if err := os.WriteFile(path, []byte("HTTP 403 Cloudflare challenge\npassword=placeholder\nauthorization: Bearer auth_placeholder\ntoken=token_placeholder\n"), 0600); err != nil {
		t.Fatal(err)
	}
	logText := readDiagnosticLog(path)
	for _, value := range []string{"placeholder", "auth_placeholder", "token_placeholder"} {
		if strings.Contains(logText, value) {
			t.Fatalf("diagnostic log leaked a sensitive value: %s", logText)
		}
	}
	if !strings.Contains(logText, "Cloudflare challenge") || !strings.Contains(logText, "[sensitive log line omitted]") {
		t.Fatalf("sanitized log lost useful context or redaction marker: %s", logText)
	}
}
