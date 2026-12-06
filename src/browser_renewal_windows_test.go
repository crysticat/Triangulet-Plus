//go:build windows

package main

import (
	"os"
	"strings"
	"testing"
)

func TestBrowserRenewalLoginFlow(t *testing.T) {
	s := buildBrowserLoginInjection()
	for _, want := range []string{"/logout", "location.replace(\"/login\")", "bridgeGetCredentials", "password"} {
		if !strings.Contains(s, want) {
			t.Fatalf("login renewal script missing %q", want)
		}
	}
}

func TestBrowserLoginInjectionSetsNonceAtEvaluationTime(t *testing.T) {
	s := buildBrowserLoginInjection("test-page-nonce")
	for _, want := range []string{
		"window.__triPlusLoginNonce = \"test-page-nonce\";",
		"bridgeGetCredentials(window.location.origin, window.__triPlusLoginNonce || \"\")",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("login injection is missing nonce setup %q", want)
		}
	}
}

func TestBrowserRenewalReturnsToStatsAfterTokenRestored(t *testing.T) {
	s := buildBrowserLoginInjection("test-page-nonce")
	for _, want := range []string{
		`sessionSet("triPlusReturnToStats", "1")`,
		`sessionGet("triPlusReturnToStats") === "1"`,
		`window.location.replace("/stats")`,
		`path !== "/stats" && path !== "/stats/"`,
		`sessionSet("triPlusReturnToStats", "0")`,
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("renewal redirect to stats is missing %q", want)
		}
	}
}

func TestUpdateNotesFormatting(t *testing.T) {
	got := shortNotes("# v71\n\n- **Fixed** start\n- `Better` update")
	for _, unwanted := range []string{"**", "`", "# v71"} {
		if strings.Contains(got, unwanted) {
			t.Fatalf("update notes retained Markdown %q: %s", unwanted, got)
		}
	}
	if !strings.Contains(got, "• Fixed start") || !strings.Contains(got, "• Better update") {
		t.Fatalf("update notes bullets were not formatted: %s", got)
	}
}

func TestBrowserRenewalExactScheduleAndRetryLimit(t *testing.T) {
	s := buildBrowserLoginInjection()
	for _, want := range []string{
		"59 * 60 * 1000 + 20 * 1000",
		`window.location.replace("/login")`,
		`window.location.assign("https://tri.pengpowers.xyz/logout")`,
		"__triPlusAutoLoginAttempts < 3",
		"after 3 attempts",
		"triPlusRenewalPending",
		"triPlusRenewalSawLogin",
		"triPlusRenewAt",
		"triPlusTokenExp",
		"window.sessionStorage",
		"renewAt <= Date.now()",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("renewal/login script missing %q", want)
		}
	}
}
func TestBrowserLoginAutofillDetectsLoginFormOnAnyTrianguletPath(t *testing.T) {
	s := buildBrowserLoginInjection()
	for _, want := range []string{
		`input[autocomplete="current-password"]`,
			`path !== "/login/" && !loginFormVisible`,
			`input[autocomplete="username"]`,
			`var loginFormDelayMs = 1000`,
			`}, loginFormDelayMs);`,
			`function clickAndType(input, value)`,
			`input.click();`,
			`input.focus();`,
			`clickAndType(username, creds.username);`,
			`clickAndType(livePassword, creds.password);`,
			`var livePassword = document.querySelector`,
			`var liveForm = livePassword.closest("form") || form;`,
			`clickAndType(livePassword, creds.password);`,
			`var submitPassword = document.querySelector`,
			`if (!submitPassword.value) clickAndType(submitPassword, creds.password);`,
			`submitPassword.dispatchEvent(new Event("change", { bubbles: true }));`,
			`submitPassword.blur();`,
			`liveForm.requestSubmit(submit);`,
			`liveForm.requestSubmit();`,
			`submit.click();`,
			`submitAccepted`,
			`if (!submitAccepted)`,
			`}, loginActionDelayMs);`,
				`window.location.origin === "https://tri.pengpowers.xyz"`,
		} {
		if !strings.Contains(s, want) {
			t.Fatalf("website login autofill missing %q", want)
		}
	}
}

func TestWebsiteOpenerResumeStartsBeforeDashboardRefresh(t *testing.T) {
	source, err := os.ReadFile("browser_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	s := string(source)
	start := strings.Index(s, "func startBrowserOpenerWhenReady(")
	endOffset := strings.Index(s[start:], "\nfunc setBrowserOpenerRunning(")
	end := start + endOffset
	if start < 0 || end < 0 {
		t.Fatal("website opener startup function was not found")
	}
	startup := s[start:end]
	startCommand := strings.Index(startup, "bridge.setRunning(true)")
	refresh := strings.Index(startup, "p.LoadCapsules()")
	if startCommand < 0 || refresh < 0 || startCommand > refresh {
		t.Fatal("website opener Start must be requested before dashboard capsule/inventory refresh")
	}
	if !strings.Contains(startup, "capsule := strings.TrimSpace(h.cfg().Capsule)") {
		t.Fatal("startup must permit the website opener to choose a capsule when none is configured")
	}
}

func TestCapsuleOpenerPersistsRunningIntentForScheduledRenewal(t *testing.T) {
	s := capsuleOpenerScript
	for _, want := range []string{
		"if (running) sessionStorage.setItem('triPlusResumeOpeningAfterLogin', '1')",
		"else sessionStorage.removeItem('triPlusResumeOpeningAfterLogin')",
		"try { sessionStorage.removeItem('triPlusResumeOpeningAfterLogin'); } catch (_) {}",
		"window.setInterval(() => {",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("running intent persistence missing %q", want)
		}
	}
}

func TestCapsuleOpenerResumesAfterAutomaticSessionRenewal(t *testing.T) {
	s := capsuleOpenerScript
	for _, want := range []string{
		"triPlusResumeOpeningAfterLogin",
		"if (running) sessionStorage.setItem('triPlusResumeOpeningAfterLogin', '1')",
		"if (resumeAfterRenewal) appRequestedRunning = true",
		"if (resumeAfterRenewal) {",
		"if (resumeAfterRenewal) appRequestedRunning = true",
		"applyAppRunningRequest();",
		"sessionStorage.removeItem('triPlusResumeOpeningAfterLogin')",
	} {
		if !strings.Contains(s, want) {
			t.Fatalf("session renewal resume behavior missing %q", want)
		}
	}
}
