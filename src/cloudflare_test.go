package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"
)

func resetCloudflareGate() {
	cloudflareGate.Lock()
	cloudflareGate.until = time.Time{}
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
