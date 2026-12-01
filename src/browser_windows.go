//go:build windows

package main

import (
	"context"
	"crypto/rand"
	"encoding/hex"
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

// buildBrowserLoginInjection fills only Triangulet's real login page. It never
// sends credentials to a login API and deliberately leaves Cloudflare checks manual.
func buildBrowserLoginInjection() string {
	return `(function() {
		try {
			if (window.location.origin !== "https://tri.pengpowers.xyz") return;

			// Independent of the capsule opener: renew exactly 59m20s after a
			// live website token is first observed. The page is then navigated
			// through /logout and the login helper below restores the session.
			var sessionTokenReady = false;
			try {
				var sessionSite = window.triangulet || (typeof triangulet !== "undefined" ? triangulet : null);
				sessionTokenReady = !!(sessionSite && sessionSite.tokenraw);
			} catch (_) {}
			if (!sessionTokenReady) {
				try {
					sessionTokenReady = document.cookie.split(";").some(function(part) {
						var cookie = part.trim();
						return cookie.indexOf("tokenraw=") === 0 && cookie.length > 9;
					});
				} catch (_) {}
			}
			if (sessionTokenReady && !window.__triPlusSessionRenewTimer) {
				window.__triPlusSessionRenewTimer = window.setTimeout(function() {
					console.info("Triangulet Plus renewing the website session at 59m20s.");
					window.location.assign("https://tri.pengpowers.xyz/logout");
				}, 59 * 60 * 1000 + 20 * 1000);
			}

			var path = window.location.pathname;
			// The hourly session renewal intentionally visits /logout first.
			// Force the site back to its sign-in form so the credential helper
			// can restore the session rather than leaving the opener logged out.
			if (path === "/logout" || path === "/logout/") {
				if (!window.__triPlusRenewalRedirected) {
					window.__triPlusRenewalRedirected = true;
					window.setTimeout(function() { window.location.replace("/login"); }, 900);
				}
				return;
			}
			if (path !== "/" && path !== "/login" && path !== "/login/") return;
			if (window.__triPlusAutoLoginInFlight || window.__triPlusAutoLoginDone) return;
			if ((window.__triPlusAutoLoginAttempts || 0) >= 3) return;
			if (typeof window.bridgeGetCredentials !== "function") return;
			window.__triPlusAutoLoginInFlight = true;
			Promise.resolve(window.bridgeGetCredentials(window.location.origin, window.__triPlusLoginNonce || "")).then(function(creds) {
				if (!creds || !creds.username || !creds.password) {
					window.__triPlusAutoLoginInFlight = false;
					return;
				}
				var bodyText = (document.body && document.body.innerText || "").toLowerCase();
				var cloudflare = bodyText.indexOf("checking your browser") >= 0 ||
					bodyText.indexOf("just a moment") >= 0 ||
					!!document.querySelector("iframe[src*='challenges.cloudflare.com'], #challenge-form, .cf-challenge");
				if (cloudflare) {
					window.__triPlusAutoLoginInFlight = false;
					return;
				}
				var password = document.querySelector('form input[type="password"]') ||
					document.querySelector('input[type="password"]');
				if (!password) {
					window.__triPlusAutoLoginInFlight = false;
					if (path === "/") window.location.assign("/login");
					return;
				}
				var form = password.closest("form");
				if (!form) {
					window.__triPlusAutoLoginInFlight = false;
					return;
				}
				var username = form.querySelector('input[name="name"], input[name="username"], input[name="user"], input[type="email"], #username, #name');
				if (!username) {
					username = Array.from(form.querySelectorAll("input")).find(function(input) {
						var type = (input.type || "text").toLowerCase();
						return type !== "password" && type !== "hidden" && type !== "submit" && type !== "checkbox";
					});
				}
				if (!username) {
					window.__triPlusAutoLoginInFlight = false;
					return;
				}
				function setValue(input, value) {
					var proto = input instanceof HTMLInputElement ? HTMLInputElement.prototype : Object.getPrototypeOf(input);
					var setter = Object.getOwnPropertyDescriptor(proto, "value");
					if (setter && setter.set) setter.set.call(input, value);
					else input.value = value;
					input.dispatchEvent(new Event("input", { bubbles: true }));
					input.dispatchEvent(new Event("change", { bubbles: true }));
				}
				setValue(username, creds.username);
				setValue(password, creds.password);
				window.__triPlusAutoLoginAttempts = (window.__triPlusAutoLoginAttempts || 0) + 1;
				window.__triPlusAutoLoginDone = true;
				window.__triPlusAutoLoginInFlight = false;
				var submit = form.querySelector('button[type="submit"], input[type="submit"]');
				if (!submit) submit = Array.from(form.querySelectorAll("button")).find(function(button) {
					return (button.type || "submit").toLowerCase() === "submit";
				});
				if (submit) submit.click();
				else if (typeof form.requestSubmit === "function") form.requestSubmit();
				else form.submit();
				console.info("Triangulet Plus submitted the website sign-in form (attempt " + window.__triPlusAutoLoginAttempts + ").");
				// If the site keeps us on the login form after a rejected or
				// failed submission, allow a small number of spaced retries.
				window.setTimeout(function() {
					var stillLogin = window.location.origin === "https://tri.pengpowers.xyz" &&
						(window.location.pathname === "/" || window.location.pathname === "/login" || window.location.pathname === "/login/") &&
					!!document.querySelector('form input[type="password"], input[type="password"]');
					if (stillLogin && window.__triPlusAutoLoginAttempts < 3) {
						window.__triPlusAutoLoginDone = false;
						window.__triPlusAutoLoginInFlight = false;
					} else if (stillLogin) {
						console.warn("Triangulet Plus stopped automatic sign-in after 3 attempts; check the saved login or website verification.");
					}
				}, 10000);
			}).catch(function(error) {
				window.__triPlusAutoLoginInFlight = false;
				console.warn("Triangulet Plus could not fill the website sign-in form.", error);
			});
		} catch (error) {
			window.__triPlusAutoLoginInFlight = false;
			console.warn("Triangulet Plus sign-in helper stopped.", error);
		}
	})();`;
}

//go:embed CapsuleOpener_MENU.js
var capsuleOpenerScript string

// launchBrowser starts or reveals the single persistent website/opener window.
var (
	browserLaunchMu sync.Mutex
	browserStartedByThisApp bool
	browserProcess *exec.Cmd
)

func launchBrowser() { startBrowserWindow(false) }

// openWebsiteForSignIn reliably reveals the persistent embedded site window and
// sends an explicit navigation to the sign-in page when there is no session.
func openWebsiteForSignIn() {
	launchBrowser()
	go func() {
		deadline := time.Now().Add(20 * time.Second)
		for time.Now().Before(deadline) {
			bridge := currentBrowserBridge()
			if bridge != nil && bridge.isReady() {
				showBrowserWindow()
				target := trianguletSiteURL + "/"
				if !bridge.hasSession() {
					target = trianguletSiteURL + "/login"
				}
				if navigateBrowserURL(target) {
					return
				}
			}
			time.Sleep(250 * time.Millisecond)
		}
		showBrowserWindow()
		messageBox("Triangulet Plus", "The website window opened, but its app connection did not become ready. Close Triangulet Plus from the tray, reopen it, and try Open website again.", mbOK|mbIconWarning)
	}()
}

// launchBrowserHidden starts the website session without showing its window.
// The dashboard and tray can reveal that same window when the user asks.
func launchBrowserHidden() { startBrowserWindow(true) }

func startBrowserWindow(hidden bool) {
	browserLaunchMu.Lock()
	defer browserLaunchMu.Unlock()

	bridge, err := ensureBrowserBridge()
	if err != nil {
		messageBox("Triangulet Plus", "Could not start the browser session bridge: "+err.Error(), mbOK|mbIconWarning)
		return
	}
	if h := browserWindowHandle(); h != 0 {
		if hidden {
			pShowWindow.Call(h, swHide)
		} else {
			pShowWindow.Call(h, swShow)
			pSetForegroundWindow.Call(h)
		}
		if bridge.isReady() || browserStartedByThisApp {
			return
		}
		// Give a just-started browser time to connect before replacing a stale
		// window from an older build. Never spawn a second process behind the
		// single-instance WebView mutex.
		for i := 0; i < 50; i++ {
			if bridge.isReady() {
				return
			}
			if browserWindowHandle() == 0 {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		if browserWindowHandle() != 0 {
			terminateBrowserProcess()
			for i := 0; i < 40 && browserWindowHandle() != 0; i++ {
				time.Sleep(50 * time.Millisecond)
			}
			if browserWindowHandle() != 0 {
				messageBox("Triangulet Plus", "An older website window is still open and cannot connect to this app. Close the website window, then click Open website again.", mbOK|mbIconWarning)
				return
			}
		}
	}
	if browserStartedByThisApp && browserProcess != nil {
		if hidden {
			return // it is already being created in the background
		}
		// A newly launched WebView can take a moment to create its HWND.
		for i := 0; i < 80; i++ {
			if h := browserWindowHandle(); h != 0 {
				pShowWindow.Call(h, swShow)
				pSetForegroundWindow.Call(h)
				return
			}
			if browserProcess == nil {
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if browserProcess != nil {
			if !hidden {
				// WebView startup can take longer than the first HWND lookup.
				// Keep the existing process and reveal it as soon as it creates
				// its window instead of silently ignoring Open website.
				go revealBrowserWindowWhenReady(30 * time.Second)
			}
			return // avoid spawning a second website process while its process is tracked
		}
	}
	browserStartedByThisApp = false
	browserProcess = nil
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
	if hidden {
		args = append(args, "--browser-hidden")
	}
	cmd := exec.Command(filepath.Clean(exe), args...)
	if err := cmd.Start(); err != nil {
		messageBox("Triangulet Plus", "Could not start the embedded website: "+err.Error(), mbOK|mbIconWarning)
		return
	}
	browserProcess = cmd
	browserStartedByThisApp = true
	go func() {
		_ = cmd.Wait()
		browserLaunchMu.Lock()
		if browserProcess == cmd {
			browserProcess = nil
			browserStartedByThisApp = false
		}
		browserLaunchMu.Unlock()
	}()
}

func revealBrowserWindowWhenReady(timeout time.Duration) {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if h := browserWindowHandle(); h != 0 {
			pShowWindow.Call(h, swShow)
			pSetForegroundWindow.Call(h)
			return
		}
		browserLaunchMu.Lock()
		alive := browserProcess != nil
		browserLaunchMu.Unlock()
		if !alive {
			return
		}
		time.Sleep(150 * time.Millisecond)
	}
}

// runBrowser hosts the real website, the original website opener opener, and the
// authenticated request bridge used by the app dashboard. A named mutex
// prevents a second embedded Triangulet window even if another launcher races.
func runBrowser(addr, key string, hidden bool) {
	runtime.LockOSThread()
	_, _, mutexErr := pCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(utf16Ptr("Local\\TrianguletPlusWebsiteWindow"))))
	if e, ok := mutexErr.(syscall.Errno); ok && e == 183 { // ERROR_ALREADY_EXISTS
		return
	}
	w, err := webview.New(false)
	if err != nil {
		messageBox("Triangulet Plus - Website", "Could not initialize the embedded browser. Install the Microsoft Edge WebView2 Runtime and try again.\n\n"+err.Error(), mbOK|mbIconWarning)
		return
	}
	defer w.Destroy()
	w.SetTitle("Triangulet Plus - Website")
	w.SetSize(1100, 760, webview.HintNone)
	if hidden {
		// Hide the native WebView HWND before its event loop starts; the page
		// still loads and keeps its authenticated session/opener alive.
		pShowWindow.Call(uintptr(w.Window()), swHide)
	}

	var bridge *browserBridge
	if addr != "" && key != "" {
		nonceBytes := make([]byte, 32)
		if _, err := rand.Read(nonceBytes); err != nil {
			messageBox("Triangulet Plus - Website", "Could not prepare secure sign-in autofill.", mbOK|mbIconWarning)
			return
		}
		pageNonce := hex.EncodeToString(nonceBytes)
		bridge = &browserBridge{addr: addr, key: key, pageNonce: pageNonce}
		w.Init(`if (window.location.origin === "https://tri.pengpowers.xyz") { window.__triPlusLoginNonce = "` + pageNonce + `"; }`)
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
			!bind("bridgeReportPull", bridge.reportPull) ||
			!bind("bridgeGetCredentials", bridge.credentialsForPage) {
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
	loginInject := buildBrowserLoginInjection()
	inject := buildBrowserOpenerInjection(capsuleOpenerScript)
	go func() {
		ticker := time.NewTicker(800 * time.Millisecond)
		defer ticker.Stop()
		for range ticker.C {
			w.Dispatch(func() {
				installBrowserCloseToTray()
				w.Eval(loginInject)
				w.Eval(inject)
			})
		}
	}()
	w.Run()
}

// startBrowserOpenerWhenReady refreshes the dashboard from the signed-in
// website and starts website opener once the dashboard target is available.
func startBrowserOpenerWhenReady(h *Hub, bridge *browserBridge, force bool) {
	if !force && !h.cfg().AutoStart {
		return
	}
	go func() {
		p := h.primary
		if !browserSessionAvailable() {
			return
		}
		if err := p.LoadCapsules(); err != nil {
			p.logf("auto-open: could not load capsules: %v", err)
			return
		}
		if err := p.SyncInventory(); err != nil {
			p.logf("auto-open: could not load inventory: %v", err)
			return
		}
		h.sync()
		capsule := h.cfg().Capsule
		if capsule == "" {
			p.mu.Lock()
			available := append([]string(nil), p.capsules...)
			p.mu.Unlock()
			if len(available) == 0 {
				p.logf("auto-open: no capsules are available")
				return
			}
			h.SelectCapsule(available[0])
			capsule = available[0]
		}
		deadline := time.Now().Add(60 * time.Second)
		for time.Now().Before(deadline) && browserSessionAvailable() {
			if bridge.setCapsule(capsule) && bridge.setRunning(true) {
				p.logf("auto-open: started website opener with capsule %s", capsule)
				return
			}
			time.Sleep(500 * time.Millisecond)
		}
		p.logf("auto-open: website opener was not ready before the startup timeout")
	}()
}

func setBrowserOpenerRunning(running bool) bool {
	bridge := currentBrowserBridge()
	return bridge != nil && bridge.setRunning(running)
}

// syncBrowserCapsule mirrors the capsule selected by the dashboard into website opener'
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
	h, _, _ := pFindWindow.Call(0, uintptr(unsafe.Pointer(title))) // FindWindowW(nil, window title)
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
