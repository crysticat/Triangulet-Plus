# v48 release notes — Visible website browser

- Added **Open website browser** to the Windows tray popup.
- Opens a separate, visible WebView2 window at the official Triangulet site so users can sign in and complete site checks manually.
- Browser runs in its own process, so closing the browser does not stop the tray app.
- Requires the Microsoft Edge WebView2 Runtime on Windows.
- Uses the WebView2-based go-webview binding (vendored native runtime library is embedded in the app package).

## Important limitation

This release adds a visible manual-login browser window. It does **not** yet route the opener's direct API requests through that browser session. Do not advertise this build as fixing Cloudflare-blocked API requests or as AFK-ready until a supported browser-backed opener bridge is implemented and verified.
