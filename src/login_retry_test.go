package main

import (
	"os"
	"strings"
	"testing"
)

// v104: a sign-in that sent nothing (the button is disabled until the person
// finishes the site's own verification) must not use up one of the three
// attempts, and must wait before the form is filled again.
func TestAutoLoginDoesNotBurnAttemptsWhenNothingWasSent(t *testing.T) {
	b, err := os.ReadFile("browser_windows.go")
	if err != nil {
		t.Fatal(err)
	}
	src := strings.ReplaceAll(string(b), "\r\n", "\n") // Windows checkouts use CRLF
	for _, want := range []string{
		"if (Date.now() < (window.__triPlusAutoLoginRetryAt || 0)) return;",
		"window.__triPlusAutoLoginAttempts = Math.max(0, window.__triPlusAutoLoginAttempts - 1);",
		"window.__triPlusAutoLoginRetryAt = Date.now() + 5000;",
	} {
		if strings.Count(src, want) != 1 {
			t.Errorf("login script must contain exactly once: %s", want)
		}
	}
	// The give-back must sit inside the "nothing was submitted" branch.
	i := strings.Index(src, "if (!submitAccepted) {")
	j := strings.Index(src, "window.__triPlusAutoLoginAttempts - 1")
	k := strings.Index(src, "window.__triPlusAutoLoginDone = true;")
	if i < 0 || j < i || k < j {
		t.Error("attempt give-back is not inside the failed-submit branch")
	}
}
