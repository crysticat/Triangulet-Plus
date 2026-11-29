//go:build !windows

package main

// launchBrowser is intentionally a no-op on non-Windows builds for this
// Windows-only WebView2 feature. Those platforms already use their system
// browser for the dashboard.
func launchBrowser() {}
