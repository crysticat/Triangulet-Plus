//go:build windows

package main

import (
	"net/url"
	"strings"
	"testing"
)

func TestBrowserBridgeUsesIncludedBrowserSession(t *testing.T) {
	s := bridgeScript(bridgeJob{ID:"1",Method:"GET",URL:"https://tri.pengpowers.xyz/data/trians"})
	for _, want := range []string{"fetch(j.URL", "credentials:'include'", "window.bridgeDeliver", "j.Headers", "window.triangulet.tokenraw", "j.Method==='NAVIGATE'"} {
		if !strings.Contains(s,want) { t.Fatalf("bridge script missing %q",want) }
	}
}

func TestBrowserBridgeOnlyRoutesTrianguletHost(t *testing.T) {
	good,_:=url.Parse("https://tri.pengpowers.xyz/api/open")
	other,_:=url.Parse("https://example.com/api/open")
	if !isTrianguletRequest(good) { t.Fatal("Triangulet URL should be eligible for browser session") }
	if isTrianguletRequest(other) { t.Fatal("unrelated host must not be routed through browser") }
}
