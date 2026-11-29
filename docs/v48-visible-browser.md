# v48: Visible embedded browser

Tracked in [issue #1](https://github.com/crysticatt/Triangulet-Plus/issues/1).

## Goal

Provide a visible, user-controlled browser surface inside Triangulet Plus so the user can open the official Triangulet site and complete login and any site security checks themselves.

## User experience

- The browser is visibly rendered in the app; it is not headless or hidden.
- The user navigates to `https://tri.pengpowers.xyz` and signs in manually.
- The user remains in control of the browser and can see what page is loaded.
- Existing v47 tray and opener features should be preserved where practical.

## Integration direction

The current Windows UI is a custom Win32/GDI renderer. A real WebView2 integration (or an equivalent supported embedded webview) is needed. The existing token receiver at `src/tokenserver.go` only accepts a token sent from the site's origin; it does not make the app's later API calls originate from the browser.

The browser integration should therefore use a clear, documented, user-visible bridge for any supported site operations. Do not rely on token copying alone as a solution to Cloudflare-blocked app requests.

## Boundaries

- No hidden or headless browser.
- No browser fingerprint spoofing or Cloudflare challenge bypass.
- No attempt to automate or conceal completion of security challenges; the user completes those manually.
- Explain any WebView2 runtime or platform requirements.

## Done when

- A browser is visibly available from Triangulet Plus.
- Manual login/navigation works and the browser stays visible.
- The opener uses a supported browser-backed path for site actions rather than assuming a copied token fixes direct app requests.
- Errors and runtime requirements are documented.
- Build/tests pass and v48 release notes are added before binaries are published.
