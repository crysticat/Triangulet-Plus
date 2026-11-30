//go:build windows

package main

import (
	"net/url"
	"strings"
	"testing"
)

func TestBrowserBridgeUsesIncludedBrowserSession(t *testing.T) {
	s := bridgeScript(bridgeJob{ID:"1",Method:"GET",URL:"https://tri.pengpowers.xyz/data/trians"})
	for _, want := range []string{"fetch(j.URL", "credentials:'include'", "window.bridgeDeliver", "j.Headers", "tokenraw=", "j.Method==='NAVIGATE'", "j.Method==='SET_CAPSULE'", "j.Method==='SET_RUNNING'"} {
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

func TestBrowserOpenerInjectionRejectsEmptyScript(t *testing.T) {
	if got := buildBrowserOpenerInjection("  \n "); got != "" {
		t.Fatalf("expected empty injection for empty script, got %q", got)
	}
}


func TestBrowserBridgeSetRunningTargetsTheWebsiteOpener(t *testing.T) {
	s := bridgeScript(bridgeJob{ID: "2", Method: "SET_RUNNING", URL: "true"})
	for _, want := range []string{"SET_RUNNING", "__triPlusSetRunning", "j.URL==='true'"} {
		if !strings.Contains(s, want) {
			t.Fatalf("set-running script missing %q", want)
		}
	}
}
