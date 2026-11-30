//go:build windows

package main

import (
	_ "embed"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	webview "github.com/moxcomic/go-webview"
	_ "github.com/moxcomic/go-webview/embedded"
)

const trianguletSiteURL = "https://tri.pengpowers.xyz"

func websiteOpenerMode() bool { return true }

//go:embed CapsuleOpener_MENU.js
var capsuleOpenerScript string

// launchBrowser starts or reveals the persistent website/opener window.
func launchBrowser() {
	if h := browserWindowHandle(); h != 0 {
		pShowWindow.Call(h, 5)
		pSetForegroundWindow.Call(h)
		return
	}
	exe, err := os.Executable()
	if err != nil {
		messageBox("Triangulet Plus", "Could not locate the application executable: "+err.Error(), mbOK|mbIconWarning)
		return
	}
	cmd := exec.Command(filepath.Clean(exe), "--browser")
	if err := cmd.Start(); err != nil {
		messageBox("Triangulet Plus", "Could not start the embedded website: "+err.Error(), mbOK|mbIconWarning)
		return
	}
	go func() { _ = cmd.Wait() }()
}

// runBrowser is the real website page. The original CapsuleOpener_MENU.js is
// evaluated in this page's JavaScript context after the user has signed in.
func runBrowser(_ string, _ string, _ bool) {
	runtime.LockOSThread()
	w, err := webview.New(false)
	if err != nil {
		messageBox("Triangulet Plus - Website", "Could not initialize the embedded browser. Install the Microsoft Edge WebView2 Runtime and try again.\n\n"+err.Error(), mbOK|mbIconWarning)
		return
	}
	defer w.Destroy()
	w.SetTitle("Triangulet Plus - Website")
	w.SetSize(1100, 760, webview.HintNone)
	w.Navigate(trianguletSiteURL)

	// Poll from the UI thread so page redirects, login and Cloudflare's normal
	// browser check can finish before the script needs triangulet.tokenraw.
	encoded, _ := json.Marshal(capsuleOpenerScript)
	inject := "(function(){if(!document.body||!window.triangulet||!window.triangulet.tokenraw||window.__triPlusOpenerInjected)return;window.__triPlusOpenerInjected=true;try{(new Function(" + string(encoded) + "))();}catch(e){window.__triPlusOpenerInjected=false;console.error('Triangulet Plus opener injection failed',e);}})();"
	go func() {
		ticker := time.NewTicker(800 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			w.Dispatch(func() { installBrowserCloseToTray(); w.Eval(inject) })
		}
	}()
	w.Run()
}

// browserWindowHandle finds the website window by its stable title.
func browserWindowHandle() uintptr {
	title := utf16Ptr("Triangulet Plus - Website")
	h, _, _ := pFindWindow.Call(uintptr(unsafe.Pointer(title)), 0)
	runtime.KeepAlive(title)
	return h
}

func showBrowserWindow() {
	if h := browserWindowHandle(); h != 0 {
		pShowWindow.Call(h, 5)
		pSetForegroundWindow.Call(h)
	}
}

func toggleBrowserWindow() {
	if h := browserWindowHandle(); h != 0 {
		if visible, _, _ := pIsWindowVisible.Call(h); visible != 0 {
			pShowWindow.Call(h, 0)
		} else {
			showBrowserWindow()
		}
	} else {
		launchBrowser()
	}
}

func hideBrowserWindow() {
	if h := browserWindowHandle(); h != 0 {
		pShowWindow.Call(h, 0)
	}
}

// Keep the WebView process and website session alive when its close button is
// clicked. Closing the window hides it; Exit in the tray menu stops the app.
var (
	browserOldWndProc uintptr
	browserWndProcCB   = syscall.NewCallback(func(hwnd, msg, wparam, lparam uintptr) uintptr {
		if msg == 0x0010 { // WM_CLOSE -> hide, do not terminate the browser process
			pShowWindow.Call(hwnd, 0)
			return 0
		}
		r, _, _ := pCallWindowProc.Call(browserOldWndProc, hwnd, msg, wparam, lparam)
		return r
	})
	pBrowserSetWndProc = syscall.NewLazyDLL("user32.dll").NewProc("SetWindowLongPtrW")
	pCallWindowProc    = syscall.NewLazyDLL("user32.dll").NewProc("CallWindowProcW")
)

func installBrowserCloseToTray() {
	if h := browserWindowHandle(); h != 0 && browserOldWndProc == 0 {
		browserOldWndProc, _, _ = pBrowserSetWndProc.Call(h, ^uintptr(3), browserWndProcCB) // GWLP_WNDPROC = -4
	}
}
