//go:build windows

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	webview "github.com/moxcomic/go-webview"
	_ "github.com/moxcomic/go-webview/embedded"
)

const trianguletSiteURL = "https://tri.pengpowers.xyz"

// launchBrowser starts a visible WebView2 session. Its same-origin fetch calls
// can serve API requests after the user completes the site's verification.
func launchBrowser() {
	b, err := ensureBrowserBridge()
	if err != nil {
		messageBox("Triangulet Plus - Browser", "Could not start the local browser-session bridge: "+err.Error(), mbOK|mbIconWarning)
		return
	}
	if b.isReady() {
		messageBox("Triangulet Plus - Browser", "The Triangulet browser session is already connected. Complete verification there, then click Refresh in the opener.", mbOK|mbIconInformation)
		return
	}
	exe, err := os.Executable()
	if err != nil {
		messageBox("Triangulet Plus", "Could not locate the application executable: "+err.Error(), mbOK|mbIconWarning)
		return
	}
	cmd := exec.Command(filepath.Clean(exe), "--browser",
		"--browser-bridge-addr", b.addr, "--browser-bridge-key", b.key)
	if err := cmd.Start(); err != nil {
		messageBox("Triangulet Plus", "Could not start the website browser: "+err.Error(), mbOK|mbIconWarning)
		return
	}
	go func() { _ = cmd.Wait() }()
}

// runBrowser is a visible, user-controlled browser. App API requests are sent
// to the page's same-origin fetch only while this browser is connected.
func runBrowser(addr, key string) {
	w, err := webview.New(false)
	if err != nil {
		messageBox("Triangulet Plus - Browser", "Could not initialize the embedded browser. Install the Microsoft Edge WebView2 Runtime and try again.\n\n"+err.Error(), mbOK|mbIconWarning)
		return
	}
	defer w.Destroy()
	w.SetTitle("Triangulet Plus - Browser Session")
	w.SetSize(1100, 760, webview.HintNone)
	if addr != "" && key != "" {
		b := &browserBridge{addr: addr, key: key}
		if err := w.Bind("bridgeDeliver", func(id, payload string) error {
			return b.postResult(id, payload)
		}); err != nil {
			messageBox("Triangulet Plus - Browser", "Could not initialize browser-session communication: "+err.Error(), mbOK|mbIconWarning)
			return
		}
		go func() {
			for {
				job, err := bridgePoll(context.Background(), addr, key)
				if err != nil {
					time.Sleep(time.Second)
					continue
				}
				if job == nil {
					continue
				}
				script := bridgeScript(*job)
				w.Dispatch(func() { w.Eval(script) })
			}
		}()
	}
	w.Navigate(trianguletSiteURL)
	w.Run()
}
