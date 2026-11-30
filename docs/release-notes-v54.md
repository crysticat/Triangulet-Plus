# Triangulet Plus v54

## Browser sign-in and session-backed opener

- Added a browser-session sign-in path: log in and complete any site verification in the embedded Triangulet website window.
- When the browser is connected, the app's existing opener UI and account data use same-origin browser requests with the site's signed-in session.
- The website window opens visibly for sign-in; the tray's **Website / Sign in** item toggles it hidden or visible while the session remains connected.
- Browser session credentials remain in the browser context; the app does not need a manually pasted token for browser-backed requests.
- The native opener continues to use its existing API client when a browser session is not available and a saved token is configured.

## HTTP 400 session renewal

- The opener recognizes only explicit session/open-limit wording in HTTP 400 responses.
- For a recognized response, it stops the current run and brings the browser to `https://tri.pengpowers.xyz/logout` so the website can renew its session.
- Sign in again in the website window if the site asks, then click **Refresh** in Triangulet Plus. The app does not automatically submit your password or retry the failed open.
- Unrecognized HTTP 400 errors are reported normally and do not cause a logout.

## How to use

1. Open Triangulet Plus v54 and choose **Website / Sign in** from the tray menu.
2. Sign in to Triangulet in the embedded website and complete any Cloudflare verification.
3. Use the tray's **Website / Sign in** item to hide the website window; the opener continues showing capsule, account, coin and inventory data.
4. If a session reset is requested, sign in again in the website window and click **Refresh**.

## Notes

- Browser-backed session support is Windows-only (WebView2).
- The website window can be shown at any time from the tray.
- This uses the site's normal sign-in and request flow; it does not bypass Cloudflare or site limits.
