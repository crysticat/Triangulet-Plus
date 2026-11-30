//go:build !windows

package main

import "net/http"

// launchBrowser is intentionally a no-op on non-Windows builds for this
// Windows-only WebView2 feature. Those platforms already use their system
// browser for the dashboard.
func websiteOpenerMode() bool { return false }
func launchBrowser() {}

func browserSessionAvailable() bool { return false }

func browserOpenerRunning() bool { return false }

func setBrowserOpenerRunning(bool) bool { return false }

func navigateBrowserURL(string) bool { return false }

func newBrowserAwareTransport(native *http.Transport) http.RoundTripper { return native }
