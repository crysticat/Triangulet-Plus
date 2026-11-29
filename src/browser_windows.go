//go:build windows

package main

import (
	"os"
	"os/exec"
	"path/filepath"

	webview "github.com/moxcomic/go-webview"
	_ "github.com/moxcomic/go-webview/embedded"
)

const trianguletSiteURL = "https://tri.pengpowers.xyz"

// launchBrowser starts a separate, visible WebView2 window. Keeping it in a
// separate process prevents the browser's UI loop from blocking the tray app.
func launchBrowser() {
	exe, err := os.Executable()
	if err != nil {
		messageBox("Triangulet Plus", "Could not locate the application executable: "+err.Error(), mbOK|mbIconWarning)
		return
	}
	cmd := exec.Command(filepath.Clean(exe), "--browser")
	if err := cmd.Start(); err != nil {
		messageBox("Triangulet Plus", "Could not start the website browser: "+err.Error(), mbOK|mbIconWarning)
		return
	}
	go func() { _ = cmd.Wait() }()
}

// runBrowser is entered before the single-instance tray mutex is created.
// The user sees a normal browser window and completes login/security checks
// themselves. No hidden browser, challenge automation, or fingerprint spoofing.
func runBrowser() {
	w, err := webview.New(false)
	if err != nil {
		messageBox("Triangulet Plus - Browser", "Could not initialize the embedded browser. Install the Microsoft Edge WebView2 Runtime and try again.\n\n"+err.Error(), mbOK|mbIconWarning)
		return
	}
	defer w.Destroy()
	w.SetTitle("Triangulet Plus - Website Login")
	w.SetSize(1100, 760, webview.HintNone)
	w.Navigate(trianguletSiteURL)
	w.Run()
}
