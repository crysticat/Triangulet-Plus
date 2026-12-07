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
			// Do not send a stopped heartbeat from the new login document.
			// The bridge must first observe sessionReady=false so it can capture
			// the previous document's fresh running heartbeat as resume intent.
			w.__triPlusPageInitialized = true;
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
func buildBrowserLoginInjection(pageNonce ...string) string {
	nonce := ""
	if len(pageNonce) > 0 {
		nonce = strings.TrimSpace(pageNonce[0])
	}
	nonceInit := ""
	if nonce != "" {
		nonceInit = `window.__triPlusLoginNonce = "` + nonce + `";`
	}
	return `(function() {
		try {
			if (window.location.origin !== "https://tri.pengpowers.xyz") return;
			// Set the per-WebView credential nonce at evaluation time as well as
			// document initialization. Some WebView2 navigations run Init before
			// location.origin is populated, which otherwise leaves autofill unable
			// to retrieve the saved credentials after a login redirect.
			` + nonceInit + `


			// Persist the renewal deadline in sessionStorage so page navigation,
			// reloads and the logout/login redirect do not silently reset the clock.
			var path = window.location.pathname;
			var sessionToken = "";
			try {
				var sessionSite = window.triangulet || (typeof triangulet !== "undefined" ? triangulet : null);
				if (sessionSite && sessionSite.tokenraw) sessionToken = String(sessionSite.tokenraw);
			} catch (_) {}
			if (!sessionToken) {
				try {
					var tokenCookie = document.cookie.split(";").map(function(part) { return part.trim(); }).find(function(cookie) {
						return cookie.indexOf("tokenraw=") === 0 && cookie.length > 9;
					});
					if (tokenCookie) {
						var rawCookie = tokenCookie.slice(9);
					try { sessionToken = decodeURIComponent(rawCookie); } catch (_) { sessionToken = rawCookie; }
					}
				} catch (_) {}
			}
			var sessionTokenReady = !!sessionToken;
			var sessionStore = null;
			try { sessionStore = window.sessionStorage; } catch (_) {}
			function sessionGet(key) {
				try { return sessionStore ? sessionStore.getItem(key) : window["__triPlusStore_" + key] || null; }
				catch (_) { return null; }
			}
			function sessionSet(key, value) {
				try { if (sessionStore) sessionStore.setItem(key, String(value)); else window["__triPlusStore_" + key] = String(value); }
				catch (_) {}
			}
			function tokenExpiry(token) {
				try {
					var pieces = String(token).split(".");
					if (pieces.length < 2) return 0;
					var payload = pieces[1].replace(/-/g, "+").replace(/_/g, "/");
					while (payload.length % 4) payload += "=";
					var decoded = decodeURIComponent(Array.prototype.map.call(atob(payload), function(ch) {
						return "%" + ("00" + ch.charCodeAt(0).toString(16)).slice(-2);
					}).join(""));
					var data = JSON.parse(decoded);
					return Number(data.exp) > 0 ? Number(data.exp) : 0;
				} catch (_) { return 0; }
			}
			var renewalPending = sessionGet("triPlusRenewalPending") === "1";
			var renewalDelay = 59 * 60 * 1000 + 20 * 1000;
			var tokenExp = sessionTokenReady ? tokenExpiry(sessionToken) : 0;
			function renewalDeadline(exp) {
				var due = exp > 0 ? exp * 1000 - 40 * 1000 : Date.now() + renewalDelay;
				return Math.max(Date.now() + 1000, due);
			}
			if (path === "/login" || path === "/login/") {
				if (renewalPending) sessionSet("triPlusRenewalSawLogin", "1");
			}
			var passwordField = document.querySelector('form input[type="password"], input[type="password"], input[autocomplete="current-password"]');
			var loginFormVisible = !!passwordField;
			var renewalSawLogin = sessionGet("triPlusRenewalSawLogin") === "1";
			if (sessionTokenReady && renewalPending && renewalSawLogin &&
				path !== "/logout" && path !== "/logout/" &&
				(path !== "/login" && path !== "/login/" || !loginFormVisible)) {
				// A renewed token is not enough: return to the actual opener page.
				// Keep this marker in same-origin sessionStorage across the redirect.
				sessionSet("triPlusReturnToStats", "1");
				sessionSet("triPlusRenewalPending", "0");
				sessionSet("triPlusRenewalSawLogin", "0");
				sessionSet("triPlusAutoLoginAttempts", "0");
				sessionSet("triPlusTokenExp", tokenExp || "");
				sessionSet("triPlusRenewAt", renewalDeadline(tokenExp));
				renewalPending = false;
			}
			// The website's opener UI is mounted on /stats. Always send a
			// successfully renewed session there before trying to resume opening.
			if (sessionTokenReady && !renewalPending && sessionGet("triPlusReturnToStats") === "1") {
				if (path !== "/stats" && path !== "/stats/") {
					if (!window.__triPlusStatsRedirecting) {
						window.__triPlusStatsRedirecting = true;
						window.location.replace("/stats");
					}
					return;
				}
				sessionSet("triPlusReturnToStats", "0");
			}
			if (sessionTokenReady && !renewalPending) {
				var savedExp = sessionGet("triPlusTokenExp") || "";
				var savedRenewAt = Number(sessionGet("triPlusRenewAt") || 0);
				if ((tokenExp > 0 && String(tokenExp) !== savedExp) || !savedRenewAt) {
					sessionSet("triPlusTokenExp", tokenExp || "");
					sessionSet("triPlusRenewAt", renewalDeadline(tokenExp));
				}
				var renewAt = Number(sessionGet("triPlusRenewAt") || 0);
				if (renewAt > 0 && window.__triPlusSessionRenewAt !== renewAt) {
					if (window.__triPlusSessionRenewTimer) window.clearTimeout(window.__triPlusSessionRenewTimer);
					window.__triPlusSessionRenewAt = renewAt;
					window.__triPlusSessionRenewTimer = window.setTimeout(function() {
						if (sessionGet("triPlusRenewalPending") === "1") return;
						sessionSet("triPlusRenewalPending", "1");
						sessionSet("triPlusRenewalSawLogin", "0");
						sessionSet("triPlusRenewAt", "0");
						console.info("Triangulet Plus renewing the website session before token expiry.");
						window.location.assign("https://tri.pengpowers.xyz/logout");
					}, Math.max(0, renewAt - Date.now()));
				}
				// A hidden WebView may throttle its timer. The 800 ms native
				// injection loop also checks the absolute deadline and renews.
				if (renewAt > 0 && renewAt <= Date.now() && sessionGet("triPlusRenewalPending") !== "1") {
					sessionSet("triPlusRenewalPending", "1");
					sessionSet("triPlusRenewalSawLogin", "0");
					sessionSet("triPlusRenewAt", "0");
					window.location.assign("https://tri.pengpowers.xyz/logout");
				}
			}
			if (sessionTokenReady && !renewalPending) sessionSet("triPlusAutoLoginAttempts", "0");
			window.__triPlusAutoLoginAttempts = Number(sessionGet("triPlusAutoLoginAttempts") || 0);
			// The hourly session renewal now goes directly to /login.
			// Force the site back to its sign-in form so the credential helper
			// can restore the session rather than leaving the opener logged out.
			if (path === "/logout" || path === "/logout/") {
				if (renewalPending) sessionSet("triPlusRenewalSawLogin", "0");
				if (!window.__triPlusRenewalRedirected) {
					window.__triPlusRenewalRedirected = true;
					window.setTimeout(function() { window.location.replace("/login"); }, 1000);
				}
				return;
			}
			// A live session needs no credential autofill. Keep the login helper
			// active only when renewal is pending and the rejected login form is
			// still visible, so an expired token can be replaced.
			if (sessionTokenReady && !(renewalPending &&
				(path === "/login" || path === "/login/") && loginFormVisible)) return;
			// Triangulet can route its login form through different paths. Only autofill
			// when a real password form is present on the verified site origin.
			if (path !== "/" && path !== "/login" && path !== "/login/" && !loginFormVisible) return;
			if (window.__triPlusAutoLoginInFlight || window.__triPlusAutoLoginDone) return;
			if (Date.now() < (window.__triPlusAutoLoginRetryAt || 0)) return;
			if (renewalPending && sessionGet("triPlusRenewalSawLogin") !== "1") return;
			if (!(window.__triPlusAutoLoginAttempts < 3)) return;
			if (typeof window.bridgeGetCredentials !== "function") return;
			window.__triPlusAutoLoginInFlight = true;
			var loginFormDelayMs = 1000;
			var loginActionDelayMs = 1000;
			// Give the /login page one second to mount its form before reading credentials and filling it.
			window.setTimeout(function() {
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
				var password = document.querySelector('form input[type="password"], form input[autocomplete="current-password"]') ||
					document.querySelector('input[type="password"], input[autocomplete="current-password"]');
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
				var username = form.querySelector('input[autocomplete="username"], input[name="name"], input[name="username"], input[name="user"], input[type="email"], #username, #name');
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
				function clickAndType(input, value) {
					input.scrollIntoView({ behavior: "auto", block: "center" });
					input.click();
					input.focus();
					var proto = input instanceof HTMLInputElement ? HTMLInputElement.prototype : Object.getPrototypeOf(input);
					var setter = Object.getOwnPropertyDescriptor(proto, "value");
					if (setter && setter.set) setter.set.call(input, "");
					else input.value = "";
					input.dispatchEvent(new Event("input", { bubbles: true }));
					if (setter && setter.set) setter.set.call(input, value);
					else input.value = value;
					try {
						input.dispatchEvent(new InputEvent("input", { bubbles: true, inputType: "insertText", data: value }));
					} catch (_) {
						input.dispatchEvent(new Event("input", { bubbles: true }));
					}
					input.dispatchEvent(new Event("change", { bubbles: true }));
				}
				// The username input event can make React/Vue replace the
				// password element. Re-query the live field after username entry.
				clickAndType(username, creds.username);
				window.setTimeout(function() {
					var livePassword = document.querySelector('form input[type="password"], input[type="password"], input[autocomplete="current-password"]');
					if (!livePassword || !livePassword.isConnected) {
						window.__triPlusAutoLoginInFlight = false;
						console.warn("Triangulet Plus could not find the live password field after entering the username.");
						return;
					}
					var liveForm = livePassword.closest("form") || form;
					clickAndType(livePassword, creds.password);
					window.setTimeout(function() {
						// Verify the password is still present on the live input
						// before submitting; a detached input must never be used.
						var submitPassword = document.querySelector('form input[type="password"], input[type="password"], input[autocomplete="current-password"]');
						if (!submitPassword || !submitPassword.isConnected) {
							window.__triPlusAutoLoginInFlight = false;
							console.warn("Triangulet Plus password field was replaced before sign-in.");
							return;
						}
						if (!submitPassword.value) clickAndType(submitPassword, creds.password);
						submitPassword.dispatchEvent(new Event("change", { bubbles: true }));
						submitPassword.blur();
						if (!submitPassword.value) {
							window.__triPlusAutoLoginInFlight = false;
							console.warn("Triangulet Plus could not fill the password field; sign-in was not submitted.");
							return;
						}
						window.__triPlusAutoLoginAttempts += 1;
						sessionSet("triPlusAutoLoginAttempts", window.__triPlusAutoLoginAttempts);
						var submit = liveForm.querySelector('button[type="submit"], input[type="submit"], button[aria-label*="log in" i], button[aria-label*="login" i], button[aria-label*="sign in" i]');
						if (!submit) submit = Array.from(liveForm.querySelectorAll("button")).find(function(button) {
							var label = (button.innerText || button.textContent || "").trim().toLowerCase();
						return (button.type || "submit").toLowerCase() === "submit" ||
							label === "login" || label === "log in" || label === "sign in";
						});
					// Prefer native form submission so built-in validation and the
					// site's framework submit handlers receive a real submit event.
					// HTMLFormElement.submit() bypasses both and can leave the page stuck.
					var submitAccepted = false;
					if (submit && submit.disabled) {
						console.warn("Triangulet Plus found the sign-in button, but it is disabled.");
					} else if (typeof liveForm.requestSubmit === "function") {
						try {
							if (submit && submit.form === liveForm) liveForm.requestSubmit(submit);
							else liveForm.requestSubmit();
							submitAccepted = true;
						} catch (submitError) {
							console.warn("Triangulet Plus native sign-in submission failed; trying the visible button.", submitError);
						}
					}
					if (!submitAccepted && submit && submit.isConnected && !submit.disabled) {
						try {
							submit.scrollIntoView({ behavior: "auto", block: "center" });
							submit.click();
							submitAccepted = true;
						} catch (clickError) {
							console.warn("Triangulet Plus could not activate the sign-in button.", clickError);
						}
					}
					if (!submitAccepted) {
						// Nothing was sent (for example the button stays disabled until the
						// person finishes the site's own verification). Do not use up one of
						// the three sign-in attempts, and wait before trying again so the
						// password is not retyped over the person's own input every cycle.
						window.__triPlusAutoLoginAttempts = Math.max(0, window.__triPlusAutoLoginAttempts - 1);
						sessionSet("triPlusAutoLoginAttempts", window.__triPlusAutoLoginAttempts);
						window.__triPlusAutoLoginRetryAt = Date.now() + 5000;
						window.__triPlusAutoLoginInFlight = false;
						window.__triPlusAutoLoginDone = false;
						console.warn("Triangulet Plus could not submit the sign-in form; the login page was left unchanged.");
						return;
					}
					window.__triPlusAutoLoginDone = true;
					window.__triPlusAutoLoginInFlight = false;
					}, loginActionDelayMs);
				}, loginActionDelayMs);
				console.info("Triangulet Plus submitted the website sign-in form (attempt " + window.__triPlusAutoLoginAttempts + ").");
				// If the site keeps us on the login form after a rejected or
				// failed submission, allow a small number of spaced retries.
				window.setTimeout(function() {
					var stillLogin = window.location.origin === "https://tri.pengpowers.xyz" &&
					!!document.querySelector('form input[type="password"], input[type="password"], input[autocomplete="current-password"]');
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
			}, loginFormDelayMs);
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
	browserRecoveryPending bool
)

func launchBrowser() { startBrowserWindow(false) }

// openWebsiteForSignIn reliably reveals the persistent embedded site window and
// sends an explicit navigation to the sign-in page when there is no session.
func openWebsiteForSignIn() {
	launchBrowser()
	// Only this explicit user action may reveal the website window. Wait for
	// its HWND rather than trying to activate it before the process creates it.
	go revealBrowserWindowWhenReady(30 * time.Second)
	go func() {
		deadline := time.Now().Add(30 * time.Second)
		for time.Now().Before(deadline) {
			bridge := currentBrowserBridge()
			if bridge != nil && bridge.isReady() {
				target := trianguletSiteURL + "/"
				if !bridge.hasSession() {
					target = trianguletSiteURL + "/login"
				}
				if navigateBrowserURL(target) {
					return
				}
			}
			time.Sleep(300 * time.Millisecond)
		}
		messageBox("Triangulet Plus", "The website window opened, but navigation could not be sent to it. Close the website window and try Open website again.", mbOK|mbIconWarning)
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
		// Recover a stale window in the background so the dashboard button
		// never freezes while waiting for the WebView bridge. Coalesce repeated
		// clicks into one recovery attempt.
		if !browserRecoveryPending {
			browserRecoveryPending = true
			go recoverStaleBrowserWindow(bridge, hidden)
		}
		return
	}
	if browserStartedByThisApp && browserProcess != nil {
		// Do not activate an already-starting browser from this background
		// path. The explicit Open website action handles the one-time reveal.
		return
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

func recoverStaleBrowserWindow(bridge *browserBridge, hidden bool) {
	defer func() {
		browserLaunchMu.Lock()
		browserRecoveryPending = false
		browserLaunchMu.Unlock()
	}()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if bridge.isReady() || browserWindowHandle() == 0 {
			return
		}
		time.Sleep(200 * time.Millisecond)
	}
	browserLaunchMu.Lock()
	if bridge.isReady() {
		browserLaunchMu.Unlock()
		return
	}
	if browserWindowHandle() != 0 {
		terminateBrowserProcess()
		for i := 0; i < 40 && browserWindowHandle() != 0; i++ {
			time.Sleep(50 * time.Millisecond)
		}
		if browserWindowHandle() != 0 {
			browserLaunchMu.Unlock()
			messageBox("Triangulet Plus", "The old website window could not be replaced. Exit the old Triangulet Plus website process from Task Manager, then reopen the app.", mbOK|mbIconWarning)
			return
		}
	}
	browserProcess = nil
	browserStartedByThisApp = false
	browserLaunchMu.Unlock()
	startBrowserWindow(hidden)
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
	loginNonce := ""
	if addr != "" && key != "" {
		nonceBytes := make([]byte, 32)
		if _, err := rand.Read(nonceBytes); err != nil {
			messageBox("Triangulet Plus - Website", "Could not prepare secure sign-in autofill.", mbOK|mbIconWarning)
			return
		}
		pageNonce := hex.EncodeToString(nonceBytes)
		loginNonce = pageNonce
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
	loginInject := buildBrowserLoginInjection(loginNonce)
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
		// Resume the website opener immediately after the browser reports its
		// restored tokenraw session. Dashboard capsule/inventory refreshes can
		// stall or fail; they must not block the website's Start command.
		capsule := strings.TrimSpace(h.cfg().Capsule)
		deadline := time.Now().Add(60 * time.Second)
		for time.Now().Before(deadline) && browserSessionAvailable() {
			if capsule != "" {
				bridge.setCapsule(capsule)
			}
			if bridge.setRunning(true) {
				statusDeadline := time.Now().Add(4 * time.Second)
				for time.Now().Before(statusDeadline) && browserSessionAvailable() {
					if bridge.isOpening() {
						if capsule != "" {
							p.logf("auto-open: started website opener with capsule %s", capsule)
						} else {
							p.logf("auto-open: resumed website opener")
						}
						// Refresh dashboard data only after the website opener
						// has confirmed that it is running.
						go func() {
							if err := p.LoadCapsules(); err != nil {
								p.logf("auto-open: capsule refresh: %v", err)
								return
							}
							if err := p.SyncInventory(); err != nil {
								p.logf("auto-open: inventory refresh: %v", err)
							}
							h.sync()
						}()
						return
					}
					time.Sleep(200 * time.Millisecond)
				}
			}
			time.Sleep(250 * time.Millisecond)
		}
		p.logf("auto-open: website opener did not report running before the startup timeout")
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
