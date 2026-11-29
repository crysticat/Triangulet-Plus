//go:build !windows

package main

import "net/http"

// launchBrowser is intentionally a no-op on non-Windows builds for this
// Windows-only WebView2 feature. Those platforms already use their system
// browser for the dashboard.
func launchBrowser() {}

func newBrowserAwareTransport(native *http.Transport) http.RoundTripper { return native }
