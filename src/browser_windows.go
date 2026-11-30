//go:build windows

package main

import (
	"context"
	_ "embed"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	webview "github.com/moxcomic/go-webview"
	_ "github.com/moxcomic/go-webview/embedded"
)

const trianguletSiteURL = "https://tri.pengpowers.xyz"

func websiteOpenerMode() bool { return true }

// buildBrowserOpenerInjection waits for the signed-in site session, then runs the
// bundled opener in the page itself. Triangulet has exposed tokenraw both as a
// page object and as a cookie, so support both forms.
func buildBrowserOpenerInjection(script string) string {
	script = strings.TrimSpace(script)
	script = strings.TrimSuffix(script, ";")
	if script == "" {
		return ""
	}
	return `(function() {
		if (!document.body) return;
		var w = window;
		if (!w.__triPlusPageInitialized) {
			w.__triPlusPageInitialized = true;
			try {
				if (typeof w.bridgeOpenerStatus === "function") {
					var openerState = w.bridgeOpenerStatus(false);
					if (openerState && typeof openerState.catch === "function") openerState.catch(console.error);
				}
			} catch (_) {}
		}
		if (w.location.protocol !== "https:" || w.location.hostname.toLowerCase() !== "tri.pengpowers.xyz") {
			if (w.__triPlusSessionReady !== false) {
				w.__triPlusSessionReady = false;
				try {
					if (typeof w.bridgeSessionState === "function") {
						var offResult = w.bridgeSessionState(false);
						if (offResult && typeof offResult.catch === "function") offResult.catch(console.error);
					}
				} catch (_) {}
			}
			w.__triPlusOpenerStatus = "waiting-for-site";
			return;
		}
		var tokenReady = false;
		try {
			var site = w.triangulet || (typeof triangulet !== "undefined" ? triangulet : null);
			tokenReady = !!(site && site.tokenraw);
		} catch (_) {}
		if (!tokenReady) {
			try {
				tokenReady = document.cookie.split(";").some(function(part) {
					var cookie = part.trim();
					return cookie.indexOf("tokenraw=") === 0 && cookie.length > 9;
				});
			} catch (_) {}
		}

		// Keep the dashboard informed when the website session appears or expires.
		if (w.__triPlusSessionReady !== tokenReady) {
			w.__triPlusSessionReady = tokenReady;
			try {
				if (typeof w.bridgeSessionState === "function") {
					var stateResult = w.bridgeSessionState(tokenReady);
					if (stateResult && typeof stateResult.catch === "function") stateResult.catch(console.error);
				}
			} catch (e) {
				console.warn("Could not report the Triangulet website session", e);
			}
		}
		if (!tokenReady) {
			w.__triPlusOpenerStatus = "waiting-for-session";
			return;
		}
		if (w.__triPlusOpenerUI && w.__triPlusOpenerUI.isConnected) {
			w.__triPlusOpenerStatus = "ready";
			return;
		}
		if (w.__triPlusOpenerInjected) return;

		w.__triPlusOpenerInjected = true;
		w.__triPlusOpenerStatus = "starting";
		function reportFailure(error) {
			w.__triPlusOpenerStatus = "error";
			if (!(w.__triPlusOpenerUI && w.__triPlusOpenerUI.isConnected)) {
				w.__triPlusOpenerInjected = false;
			}
			console.error("Triangulet Plus could not start the capsule opener", error);
			if (document.getElementById("triPlusOpenerError")) return;
			var notice = document.createElement("div");
			notice.id = "triPlusOpenerError";
			notice.textContent = "Triangulet Plus could not load the capsule opener. Reload this website window and try again.";
			Object.assign(notice.style, {
				position: "fixed", top: "12px", right: "12px", zIndex: "2147483647",
				maxWidth: "360px", padding: "12px 16px", borderRadius: "8px",
				background: "#7a2020", color: "#fff", font: "14px sans-serif",
				boxShadow: "0 4px 16px rgba(0,0,0,.35)"
			});
			document.body.appendChild(notice);
		}
		try {
			Promise.resolve().then(function() {
				return ` + script + `;
			}).then(function() {
				if (w.__triPlusOpenerUI && w.__triPlusOpenerUI.isConnected) {
					w.__triPlusOpenerStatus = "ready";
					return;
				}
				w.__triPlusOpenerInjected = false;
				reportFailure(new Error("the opener script finished without adding its UI"));
			}).catch(reportFailure);
		} catch (error) {
			reportFailure(error);
		}
	})();`;
}

//go:embed CapsuleOpener_MENU.js
var capsuleOpenerScript string

// launchBrowser starts or reveals the persistent website/opener window.
var (
	browserLaunchMu sync.Mutex
	browserStartedByThisApp bool
)

// launchBrowser starts or reveals the persistent website/opener window.
func launchBrowser() {
	browserLaunchMu.Lock()
	defer browserLaunchMu.Unlock()

	bridge, err := ensureBrowserBridge()
	if err != nil {
		messageBox("Triangulet Plus", "Could not start the browser session bridge: "+err.Error(), mbOK|mbIconWarning)
		return
	}
	if h := browserWindowHandle(); h != 0 {
		if bridge.isReady() || browserStartedByThisApp {
			pShowWindow.Call(h, 5)
			pSetForegroundWindow.Call(h)
			return
		}
		// A v58 browser process may still be open after the app was updated.
		// It has no bridge poller, so replace it with the connected v59 WebView.
		terminateBrowserProcess()
		for i := 0; i < 20 && browserWindowHandle() != 0; i++ {
			time.Sleep(50 * time.Millisecond)
		}
	}
	if browserStartedByThisApp {
		browserStartedByThisApp = false
	}
	exe, err := os.Executable()
	if err != nil {
		messageBox("Triangulet Plus", "Could not locate the application executable: "+err.Error(), mbOK|mbIconWarning)
		return
	}
	args := []string{
		"--browser",
		"--data", dataDir(),
		"--browser-bridge-addr", bridge.addr,
		"--browser-bridge-key", bridge.key,
	}
	cmd := exec.Command(filepath.Clean(exe), args...)
	if err := cmd.Start(); err != nil {
		messageBox("Triangulet Plus", "Could not start the embedded website: "+err.Error(), mbOK|mbIconWarning)
		return
	}
	browserStartedByThisApp = true
	go func() { _ = cmd.Wait() }()
}

// runBrowser hosts the real website, the original Bmincs opener, and the
// authenticated request bridge used by the app dashboard.
func runBrowser(addr, key string, _ bool) {
	runtime.LockOSThread()
	w, err := webview.New(false)
	if err != nil {
		messageBox("Triangulet Plus - Website", "Could not initialize the embedded browser. Install the Microsoft Edge WebView2 Runtime and try again.\n\n"+err.Error(), mbOK|mbIconWarning)
		return
	}
	defer w.Destroy()
	w.SetTitle("Triangulet Plus - Website")
	w.SetSize(1100, 760, webview.HintNone)

	var bridge *browserBridge
	if addr != "" && key != "" {
		bridge = &browserBridge{addr: addr, key: key}
		bind := func(name string, fn any) bool {
			if err := w.Bind(name, fn); err != nil {
				messageBox("Triangulet Plus - Website", "Could not initialize the app connection ("+name+"): "+err.Error(), mbOK|mbIconWarning)
				return false
			}
			return true
		}
		if !bind("bridgeDeliver", bridge.postResult) ||
			!bind("bridgeSessionState", bridge.reportSessionState) ||
			!bind("bridgeOpenerStatus", bridge.reportOpenerStatus) ||
			!bind("bridgeReportPull", bridge.reportPull) {
			return
		}
		_ = bridge.reportSessionState(false)
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		go func() {
			for {
				job, pollErr := bridgePoll(ctx, addr, key)
				if pollErr != nil {
					if ctx.Err() != nil {
						return
					}
					time.Sleep(150 * time.Millisecond)
					continue
				}
				if job != nil {
					script := bridgeScript(*job)
					w.Dispatch(func() { w.Eval(script) })
				}
			}
		}()
	}

	w.Navigate(trianguletSiteURL)

	// The site can take time to finish login and its normal browser check.
	// The bundled opener is added only after the page exposes its live session.
	inject := buildBrowserOpenerInjection(capsuleOpenerScript)
	go func() {
		ticker := time.NewTicker(800 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			w.Dispatch(func() { installBrowserCloseToTray(); w.Eval(inject) })
		}
	}()
	w.Run()
}

func setBrowserOpenerRunning(running bool) bool {
	bridge := currentBrowserBridge()
	return bridge != nil && bridge.setRunning(running)
}

// syncBrowserCapsule mirrors the capsule selected by the dashboard into Bmincs'
// dropdown. Least, Wishlist, Hunt and Next therefore use the same target in both UIs.
func syncBrowserCapsule(h *Hub, stop <-chan struct{}) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	last := ""
	lastSent := time.Time{}
	for {
		select {
		case <-stop:
			return
		case <-ticker.C:
			if !browserSessionAvailable() {
				last = ""
				lastSent = time.Time{}
				continue
			}
			capsule := h.cfg().Capsule
			if capsule == "" || (capsule == last && time.Since(lastSent) < 5*time.Second) {
				continue
			}
			if bridge := currentBrowserBridge(); bridge != nil && bridge.setCapsule(capsule) {
				last = capsule
				lastSent = time.Now()
			}
		}
	}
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

// The website runs in its own process so the tray app can stay responsive.
// Selecting Quit must stop that process too, otherwise the opener would keep running.
func terminateBrowserProcess() {
	h := browserWindowHandle()
	if h == 0 {
		return
	}
	var pid uint32
	pBrowserGetPID.Call(h, uintptr(unsafe.Pointer(&pid)))
	if pid == 0 {
		return
	}
	process, _, _ := pBrowserOpenProcess.Call(0x0001 /* PROCESS_TERMINATE */, 0, uintptr(pid))
	if process == 0 {
		return
	}
	pBrowserTerminate.Call(process, 0)
	pBrowserCloseHandle.Call(process)
}

// Keep the WebView process and website session alive when its close button is
// clicked. Closing the window hides it; Exit in the tray menu stops the app.
var (
	pBrowserGetPID      = user32.NewProc("GetWindowThreadProcessId")
	pBrowserOpenProcess = kernel32.NewProc("OpenProcess")
	pBrowserTerminate   = kernel32.NewProc("TerminateProcess")
	pBrowserCloseHandle = kernel32.NewProc("CloseHandle")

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
