//go:build windows

package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestBrowserBridgeUsesIncludedBrowserSession(t *testing.T) {
	s := bridgeScript(bridgeJob{ID:"1",Method:"GET",URL:"https://tri.pengpowers.xyz/data/trians"})
	for _, want := range []string{"fetch(j.URL", "credentials:'include'", "window.bridgeDeliver", "j.Headers", "tokenraw=", "j.Method==='NAVIGATE'", "j.Method==='SET_CAPSULE'", "j.Method==='SET_RUNNING'", "j.Method==='SET_DELAY'"} {
		if !strings.Contains(s,want) { t.Fatalf("bridge script missing %q",want) }
	}
}

func TestBrowserBridgeOnlyRoutesTrianguletHost(t *testing.T) {
	good,_:=url.Parse("https://tri.pengpowers.xyz/api/open")
	other,_:=url.Parse("https://example.com/api/open")
	if !isTrianguletRequest(good) { t.Fatal("Triangulet URL should be eligible for browser session") }
	if isTrianguletRequest(other) { t.Fatal("unrelated host must not be routed through browser") }
}


func TestBrowserOpenerInjectionSupportsSignedInPageSession(t *testing.T) {
	script := "(async function TrianguletOpener() { return true; })()"
	got := buildBrowserOpenerInjection(script)
	for _, want := range []string{
		"tokenraw=",
		"typeof triangulet !== \"undefined\"",
		"waiting-for-session",
		"bridgeSessionState(tokenReady)",
		"w.location.hostname.toLowerCase() !== \"tri.pengpowers.xyz\"",
		"return (async function TrianguletOpener() { return true; })()",
		"__triPlusOpenerUI",
		".catch(reportFailure)",
		"triPlusOpenerError",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("browser opener injection missing %q", want)
		}
	}
}

func TestBrowserOpenerInjectionPreservesRunningHeartbeatUntilSessionEnds(t *testing.T) {
	s := buildBrowserOpenerInjection("window.__triPlusTest = true")
	if strings.Contains(s, "bridgeOpenerStatus(false)") {
		t.Fatal("new login document must not clear the running heartbeat before session loss is recorded")
	}
	if !strings.Contains(s, "bridgeSessionState(false)") {
		t.Fatal("login document must report session loss so the bridge can capture resume intent")
	}
}

func TestBrowserOpenerInjectionRejectsEmptyScript(t *testing.T) {
	if got := buildBrowserOpenerInjection("  \n "); got != "" {
		t.Fatalf("expected empty injection for empty script, got %q", got)
	}
}


func TestBrowserBridgeQueuesCapsuleBeforeOpenerUI(t *testing.T) {
	s := bridgeScript(bridgeJob{ID: "3", Method: "SET_CAPSULE", URL: "Chess"})
	if !strings.Contains(s, "window.__triPlusPendingCapsule=j.URL") {
		t.Fatal("capsule request should be queued while the website opener UI is not mounted")
	}
}

func TestWebsiteOpenerAppliesPendingCapsuleAndSelectsDefaultForStart(t *testing.T) {
	for _, want := range []string{
		"window.__triPlusPendingCapsule",
		"appRequestedRunning === true",
		"packSelect.selectedIndex = 1",
	} {
		if !strings.Contains(capsuleOpenerScript, want) {
			t.Fatalf("website opener startup script missing %q", want)
		}
	}
}

func TestBrowserBridgeQueuesStartIfOpenerControlIsNotReady(t *testing.T) {
	s := bridgeScript(bridgeJob{ID: "4", Method: "SET_RUNNING", URL: "true"})
	for _, want := range []string{
		"window.__triPlusPendingRunning=desired;",
		"window.__triPlusSetRunning(desired)",
		"ok=applied||desired;",
		"Status:ok?202:503",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("queued Start handoff missing %q", want)
		}
	}
}

func TestBrowserBridgeSetRunningTargetsTheWebsiteOpener(t *testing.T) {
	s := bridgeScript(bridgeJob{ID: "2", Method: "SET_RUNNING", URL: "true"})
	for _, want := range []string{"SET_RUNNING", "__triPlusSetRunning", "j.URL==='true'", "__triPlusPendingRunning=desired", "Status:ok?202:503"} {
		if !strings.Contains(s, want) {
			t.Fatalf("set-running script missing %q", want)
		}
	}
}

func TestWebsiteOpenerDashboardStartDoesNotDependOnDOMClick(t *testing.T) {
	for _, want := range []string{
		"function setOpenerRunning(wanted",
		"running = true;",
		"reportOpenerStatus(true)",
		"if (!setOpenerRunning(wanted, 'dashboard')) return false;",
		"if (wanted && !selectedPack)",
	} {
		if !strings.Contains(capsuleOpenerScript, want) {
			t.Fatalf("dashboard Start state handling missing %q", want)
		}
	}
	if strings.Contains(capsuleOpenerScript, "startBtn.click()") || strings.Contains(capsuleOpenerScript, "stopBtn.click()") {
		t.Fatal("dashboard Start/Stop must use the opener state transition, not synthetic DOM clicks")
	}
	if !strings.Contains(capsuleOpenerScript, "statusReportQueue = statusReportQueue.then") {
		t.Fatal("opener status reports must be serialized to prevent stale heartbeat races")
	}
	if !strings.Contains(capsuleOpenerScript, "activeOpenController.abort()") {
		t.Fatal("Stop must cancel an in-flight opening request where possible")
	}
}

func TestBrowserLoginInjectionOnlyRunsOnTheTrianguletOrigin(t *testing.T) {
	s := buildBrowserLoginInjection()
	for _, want := range []string{
		"window.location.origin !== \"https://tri.pengpowers.xyz\"",
		"window.bridgeGetCredentials(window.location.origin, window.__triPlusLoginNonce || \"\")",
		`input[type="password"]`,
		"checking your browser",
		"liveForm.requestSubmit()",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("login injection missing %q", want)
		}
	}
}

func TestCredentialBridgeRejectsOtherOrigins(t *testing.T) {
	calls := 0
	b := &browserBridge{
		key: "test-key",
		getCredentials: func() (string, string) {
			calls++
			return "test-user", "test-password"
		},
	}
	bad := httptest.NewRequest(http.MethodPost, "/bridge/credentials", strings.NewReader(`{"origin":"https://example.com"}`))
	bad.Header.Set("X-Bridge-Key", "test-key")
	badRec := httptest.NewRecorder()
	b.handleCredentials(badRec, bad)
	if badRec.Code != http.StatusForbidden {
		t.Fatalf("bad origin status = %d, want %d", badRec.Code, http.StatusForbidden)
	}
	if calls != 0 {
		t.Fatal("credentials callback ran for an untrusted origin")
	}

	good := httptest.NewRequest(http.MethodPost, "/bridge/credentials", strings.NewReader(`{"origin":"https://tri.pengpowers.xyz"}`))
	good.Header.Set("X-Bridge-Key", "test-key")
	goodRec := httptest.NewRecorder()
	b.handleCredentials(goodRec, good)
	if goodRec.Code != http.StatusOK {
		t.Fatalf("trusted origin status = %d, want %d", goodRec.Code, http.StatusOK)
	}
	var got bridgeCredentialsResponse
	if err := json.Unmarshal(goodRec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Username != "test-user" || got.Password != "test-password" {
		t.Fatalf("credentials = %#v", got)
	}
	if got := goodRec.Header().Get("Cache-Control"); got != "no-store" {
		t.Fatalf("cache-control = %q, want no-store", got)
	}
}

func TestCredentialsForPageRequiresTheWebViewNonce(t *testing.T) {
	b := &browserBridge{addr: "127.0.0.1:1", key: "key", pageNonce: "expected"}
	if _, err := b.credentialsForPage("https://example.com", "expected"); err == nil {
		t.Fatal("expected an untrusted origin to be rejected")
	}
	if _, err := b.credentialsForPage("https://tri.pengpowers.xyz", "wrong"); err == nil {
		t.Fatal("expected a wrong page nonce to be rejected")
	}
}

func TestWebsiteOpenerDelayConfig(t *testing.T) {
	if !strings.Contains(capsuleOpenerScript, "let openDelayMs = 0.01;") ||
		!strings.Contains(capsuleOpenerScript, "window.__triPlusSetDelay") ||
		!strings.Contains(capsuleOpenerScript, "setTimeout(r, Math.max(1, openDelayMs))") ||
		!strings.Contains(capsuleOpenerScript, "setTimeout(r, 100)") {
		t.Fatal("website opener must use its configurable delay while yielding safely when running and idle")
	}
	if !strings.Contains(capsuleOpenerScript, "Owned and maintained by") ||
		!strings.Contains(capsuleOpenerScript, "crysticat") {
		t.Fatal("opener ownership credit should name crysticatt")
	}
}

func TestSaveWebsiteCredentialsProtectsAndListsLogin(t *testing.T) {
	dir := t.TempDir()
	h := NewHub(dir)
	defer h.Close()
	if err := h.SaveWebsiteCredentials("test-user", "test-password"); err != nil {
		t.Fatal(err)
	}
	cfg := h.cfg()
	if cfg.Username != "test-user" || cfg.Password != "test-password" {
		t.Fatalf("saved login not active: %#v", cfg)
	}
	accounts, idx := h.Accounts()
	if idx != 0 || len(accounts) != 1 || accounts[0].Name != "test-user" || accounts[0].Password != "test-password" {
		t.Fatalf("saved accounts = %#v, index %d", accounts, idx)
	}
	if sealImpl != nil {
		raw, err := os.ReadFile(filepath.Join(dir, "config.json"))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "test-password") {
			t.Fatal("config.json contains the plaintext password")
		}
	}
}


func TestBrowserWebsiteOpenerStartButtonStartsOpening(t *testing.T) {
	for _, want := range []string{
		"startBtn.addEventListener('click'",
		"running = true;",
		"reportOpenerStatus(true)",
		"startBtn.disabled = true;",
		"stopBtn.disabled = false;",
	} {
		if !strings.Contains(capsuleOpenerScript, want) {
			t.Fatalf("website Start button flow missing %q", want)
		}
	}
}

func TestBrowserWebsiteOpenerRenewsRejectedSessions(t *testing.T) {
	for _, want := range []string{
		"response.status === 401",
		"response.status === 403",
		"isCloudflareChallengeResponse(response, body)",
		"triPlusRenewalPending",
	} {
		if !strings.Contains(capsuleOpenerScript, want) {
			t.Fatalf("website session recovery missing %q", want)
		}
	}
}

func TestBrowserBridgeOpenerStatusHeartbeatAndExpiry(t *testing.T) {
	b := &browserBridge{openerRunning: true, openerStatusAt: time.Now()}
	if !b.isOpening() {
		t.Fatal("fresh running status should be visible")
	}
	b.mu.Lock()
	b.openerStatusAt = time.Now().Add(-6 * time.Second)
	b.mu.Unlock()
	if b.isOpening() {
		t.Fatal("stale running status should expire")
	}
}

func TestBrowserOpenerScriptReportsStatusHeartbeat(t *testing.T) {
	if !strings.Contains(capsuleOpenerScript, "window.setInterval(() => {") || !strings.Contains(capsuleOpenerScript, "reportOpenerStatus(running);") {
		t.Fatal("website opener must periodically synchronize its running state and persist renewal intent")
	}
}

func TestBrowserBridgeWaitsForFreshStartStopHeartbeat(t *testing.T) {
	b := &browserBridge{openerRunning: false, openerStatusAt: time.Now()}
	after := time.Now()
	if b.waitForOpenerState(false, after, 120*time.Millisecond) {
		t.Fatal("pre-command stopped heartbeat must not confirm a new Stop command")
	}
	go func() {
		time.Sleep(40 * time.Millisecond)
		b.mu.Lock()
		b.openerRunning = true
		b.openerStatusAt = time.Now()
		b.mu.Unlock()
	}()
	if !b.waitForOpenerState(true, after, time.Second) {
		t.Fatal("fresh running heartbeat should confirm Start")
	}
}
