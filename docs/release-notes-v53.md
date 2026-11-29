# Triangulet Plus v53

## Browser-backed API session (Windows)

- The embedded website window now acts as a visible browser session, not just a place to complete verification.
- When the browser is open and connected, requests to the Triangulet site are sent through same-origin browser `fetch` with the browser's included cookies and the app's authorization header.
- The browser connection uses a loopback-only bridge with a random per-launch key. The app only routes requests for `tri.pengpowers.xyz` through it; other hosts keep using the native HTTP client.
- The browser remains user-controlled. Complete Cloudflare verification and log in yourself in the visible window.
- If Cloudflare still returns a verification page, the existing request pause remains active. Click Refresh once after verification; the app does not bypass or automate the challenge.

## How to use

1. Install v53 and open Triangulet Plus.
2. If you see a Cloudflare notice, open the website from the app's tray menu.
3. Complete the verification and log in in the embedded browser.
4. Return to Triangulet Plus and click **Refresh** once.
5. If a challenge still appears, Cloudflare is still blocking the request; copy the support report rather than repeatedly retrying or pasting the token.

## Notes

- Browser-backed requests are Windows-only in this release, using the app's embedded WebView2 window.
- The browser window must stay open for the shared session to be used.
- This is session reuse, not a Cloudflare bypass. The site can still deny API access.
