package main

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// loginServer only knows POST <path> with {<field>: user, password: pass}.
func loginServer(path, field, user, pass, token string, opens *int64) *httptest.Server {
	resetCloudflareGate()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == path && r.Method == "POST":
			var b map[string]string
			json.NewDecoder(r.Body).Decode(&b)
			if _, has := b[field]; !has {
				w.WriteHeader(400)
				return
			}
			if b[field] != user || b["password"] != pass {
				w.WriteHeader(401)
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"ok": true, "data": map[string]string{"token": token}})
		case r.URL.Path == "/api/open":
			if r.Header.Get("authorization") != token {
				w.WriteHeader(401)
				return
			}
			atomic.AddInt64(opens, 1)
			json.NewEncoder(w).Encode(map[string]any{"rarity": "Rare", "trian": "X", "new": false})
		default:
			w.WriteHeader(404)
		}
	}))
}

func TestLoginDiscoversEndpoint(t *testing.T) {
	var opens int64
	srv := loginServer("/api/auth/login", "username", "crysticat", "hunter2", testJWT, &opens)
	defer srv.Close()

	t.Setenv("TRIOPENER_DIR", t.TempDir())
	a := NewApp(dataDir())
	a.cfg.BaseURL = srv.URL
	if err := a.SetCredentials("crysticat", "hunter2"); err != nil {
		t.Fatal(err)
	}
	if err := a.Login(); err != nil {
		t.Fatalf("login: %v", err)
	}
	s := a.Snapshot()
	if !s.HasToken || !strings.Contains(s.Info, "Logged in") {
		t.Fatalf("snapshot = %+v", s)
	}
	if a.cfg.LoginPath != "/api/auth/login" || a.cfg.LoginField != "username" {
		t.Fatalf("remembered %q %q", a.cfg.LoginPath, a.cfg.LoginField)
	}
}

func TestLoginWrongPassword(t *testing.T) {
	var opens int64
	srv := loginServer("/api/login", "name", "crysticat", "hunter2", testJWT, &opens)
	defer srv.Close()

	t.Setenv("TRIOPENER_DIR", t.TempDir())
	a := NewApp(dataDir())
	a.cfg.BaseURL = srv.URL
	a.SetCredentials("crysticat", "wrong")
	err := a.Login()
	if err == nil || !strings.Contains(err.Error(), "wrong username or password") {
		t.Fatalf("err = %v", err)
	}
	if a.Snapshot().HasToken {
		t.Fatal("should not have a token")
	}
}

func TestLoginNoEndpoint(t *testing.T) {
	var opens int64
	srv := loginServer("/somewhere/else", "name", "u", "p", testJWT, &opens)
	defer srv.Close()
	t.Setenv("TRIOPENER_DIR", t.TempDir())
	a := NewApp(dataDir())
	a.cfg.BaseURL = srv.URL
	a.SetCredentials("u", "p")
	err := a.Login()
	if err == nil || !strings.Contains(err.Error(), "loginPath") {
		t.Fatalf("err = %v", err)
	}
}

func TestCredentialsAreProtectedInConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TRIOPENER_DIR", dir)
	a := NewApp(dataDir())
	if err := a.SetCredentials("someone", ""); err == nil {
		t.Fatal("expected error when no password given")
	}
	if err := a.SetCredentials("someone", "pw123"); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		t.Fatal(err)
	}
	raw := string(b)
	if !strings.Contains(raw, `"username": "someone"`) {
		t.Fatalf("username was not saved:\n%s", raw)
	}
	if sealImpl != nil && strings.Contains(raw, "pw123") {
		t.Fatalf("config.json should protect the password on this platform:\n%s", raw)
	}
	if sealImpl == nil && !strings.Contains(raw, `"password": "pw123"`) {
		t.Fatalf("expected plaintext fallback when platform protection is unavailable:\n%s", raw)
	}

	// The same application config must restore the password after a restart.
	a2 := NewApp(dataDir())
	if s := a2.Snapshot(); s.Password != "pw123" || s.Username != "someone" || !s.HasCreds {
		t.Fatalf("snapshot = %+v", s)
	}
}

func TestSetDelayAndTally(t *testing.T) {
	t.Setenv("TRIOPENER_DIR", t.TempDir())
	a := NewApp(dataDir())
	a.SetDelay(40)
	if a.Snapshot().DelayMs != 40 {
		t.Fatal("delay not stored")
	}
	if !strings.Contains(a.Snapshot().Tally, "Nothing opened") {
		t.Fatal("empty tally text wrong")
	}
	a.record(openResp{Rarity: "Rare", Trian: "A", New: true}, "OG")
	a.record(openResp{Rarity: "Rare", Trian: "A"}, "OG")
	a.record(openResp{Rarity: "Mystical", Trian: "B"}, "OG")
	tl := a.Snapshot().Tally
	if !strings.Contains(tl, "Rare (2)") || !strings.Contains(tl, "A x2") || strings.Index(tl, "Rare") > strings.Index(tl, "Mystical") {
		t.Fatalf("tally = %q", tl)
	}
}

func TestAutoReloginWhenTokenRejected(t *testing.T) {
	var opens int64
	srv := loginServer("/api/login", "name", "u", "p", testJWT, &opens)
	defer srv.Close()

	t.Setenv("TRIOPENER_DIR", t.TempDir())
	a := NewApp(dataDir())
	a.cfg.BaseURL = srv.URL
	a.cfg.DelayMs = 1
	a.SetCredentials("u", "p")
	a.mu.Lock()
	a.setTokenLocked("eyJhbGciOiJIUzI1NiJ9.eyJ4IjoxfQ.stale") // old/invalid token
	a.cfg.Capsule = "OG"
	a.mu.Unlock()

	a.StartAsync()
	time.Sleep(400 * time.Millisecond)
	a.Stop()
	time.Sleep(150 * time.Millisecond) // let the loop goroutine finish before the temp dir is removed
	if n := atomic.LoadInt64(&opens); n < 5 {
		t.Fatalf("expected opens after auto re-login, got %d (info=%q notice=%q)", n, a.Snapshot().Info, a.Snapshot().Notice)
	}
}

func TestStartAsyncLogsInWhenNoToken(t *testing.T) {
	var opens int64
	srv := loginServer("/api/login", "name", "u", "p", testJWT, &opens)
	defer srv.Close()
	t.Setenv("TRIOPENER_DIR", t.TempDir())
	a := NewApp(dataDir())
	a.cfg.BaseURL = srv.URL
	a.cfg.DelayMs = 1
	a.SetCredentials("u", "p")
	a.SelectCapsule("OG")
	a.StartAsync()
	time.Sleep(400 * time.Millisecond)
	a.Stop()
	time.Sleep(150 * time.Millisecond) // let the loop goroutine finish before the temp dir is removed
	if atomic.LoadInt64(&opens) == 0 {
		t.Fatalf("no opens; info=%q", a.Snapshot().Info)
	}
}

// A "no" from the first address/field tried must not end the search when none has worked yet.
func TestLoginKeepsLookingAfterFirstNo(t *testing.T) {
	var opens int64
	// the site only knows field "username": the first try ("name") answers 401
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/login" && r.Method == "POST" {
			var b map[string]string
			json.NewDecoder(r.Body).Decode(&b)
			if b["username"] != "crysticat" || b["password"] != "hunter2" {
				w.WriteHeader(401)
				w.Write([]byte(`{"error":"Invalid username"}`))
				return
			}
			json.NewEncoder(w).Encode(map[string]any{"token": testJWT})
			return
		}
		_ = opens
		w.WriteHeader(200)
		w.Write([]byte(`{}`))
	}))
	defer srv.Close()
	t.Setenv("TRIOPENER_DIR", t.TempDir())
	a := NewApp(dataDir())
	a.cfg.BaseURL = srv.URL
	a.SetCredentials("crysticat", "hunter2")
	if err := a.Login(); err != nil {
		t.Fatalf("login: %v", err)
	}
	if a.cfg.LoginField != "username" {
		t.Fatalf("remembered field %q", a.cfg.LoginField)
	}
}

func TestLoginShowsSiteReply(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(401)
		w.Write([]byte(`{"error":"Invalid username"}`))
	}))
	defer srv.Close()
	t.Setenv("TRIOPENER_DIR", t.TempDir())
	a := NewApp(dataDir())
	a.cfg.BaseURL = srv.URL
	a.SetCredentials("u", "p")
	err := a.Login()
	if err == nil || !errors.Is(err, errRejected) || !strings.Contains(err.Error(), "Invalid username") || !strings.Contains(err.Error(), "401") {
		t.Fatalf("err = %v", err)
	}
}

// A plain 403 (a block, not a bad password) is not reported as a wrong password and is retried.
func TestLogin403BlockIsNotWrongPassword(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		w.Write([]byte(`<html>Forbidden</html>`))
	}))
	defer srv.Close()
	t.Setenv("TRIOPENER_DIR", t.TempDir())
	a := NewApp(dataDir())
	a.cfg.BaseURL = srv.URL
	a.SetCredentials("u", "p")
	err := a.Login()
	if err == nil || errors.Is(err, errRejected) || !strings.Contains(err.Error(), "refused the login") {
		t.Fatalf("err = %v", err)
	}
}

func TestLoginCloudflareChallenge(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cf-Mitigated", "challenge")
		w.WriteHeader(403)
		w.Write([]byte(`<!DOCTYPE html><title>Just a moment...</title>`))
	}))
	defer srv.Close()
	t.Setenv("TRIOPENER_DIR", t.TempDir())
	a := NewApp(dataDir())
	a.cfg.BaseURL = srv.URL
	a.SetCredentials("u", "p")
	err := a.Login()
	if !errors.Is(err, errChallenge) {
		t.Fatalf("err = %v", err)
	}
	// and the retry loop gives up instead of hammering the site
	done := make(chan error, 1)
	go func() { done <- a.LoginRetry(nil) }()
	select {
	case e := <-done:
		if !errors.Is(e, errChallenge) {
			t.Fatalf("retry err = %v", e)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("LoginRetry kept retrying")
	}
}

func TestPasteToken(t *testing.T) {
	t.Setenv("TRIOPENER_DIR", t.TempDir())
	h := NewHub(dataDir())
	defer h.Close()

	// PasteToken asynchronously refreshes the capsule list. Point that request
	// at a recently closed local port so this test can never contact the live site.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}
	h.primary.mu.Lock()
	h.primary.cfg.BaseURL = "http://" + addr
	h.primary.mu.Unlock()

	if _, err := h.PasteToken("nonsense"); err == nil {
		t.Fatal("expected an error for text with no token")
	}
	if _, err := h.PasteToken(testJWT); err != nil {
		t.Fatal(err)
	}
	if !h.Snapshot().HasToken {
		t.Fatal("token not stored")
	}
}

func TestChallengeIsNotATokenProblem(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(403)
		w.Write([]byte(`<html><title>Just a moment...</title></html>`))
	}))
	defer srv.Close()
	t.Setenv("TRIOPENER_DIR", t.TempDir())
	a := NewApp(dataDir())
	a.cfg.BaseURL = srv.URL
	a.setTokenLocked(testJWT)
	err := a.LoadCapsules()
	var be blockedError
	if !errors.As(err, &be) {
		t.Fatalf("err = %v", err)
	}
	if strings.Contains(a.Snapshot().Notice, "rejected or expired") {
		t.Fatalf("notice blames the token: %q", a.Snapshot().Notice)
	}
	if _, err := a.openOnce("OG"); !errors.As(err, &be) {
		t.Fatalf("open err = %v", err)
	}
}
