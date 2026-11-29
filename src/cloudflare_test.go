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
