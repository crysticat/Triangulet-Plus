# triangulet plus v58

## windows

- fixes the capsule opener not appearing after website sign-in.
- detects the signed-in page session from the current `tokenraw` cookie or the page's `triangulet.tokenraw` value.
- checks the current token again for every request, so website token refreshes are picked up without pasting a token.
- runs the bundled opener in the website page and reports injection failures instead of silently skipping startup.
- keeps the existing session-reset handling and system tray behavior.

## mac

- includes updated app bundles for intel and apple silicon.
- keeps the existing local dashboard and app-side opener; the embedded website opener remains windows-only.

## notes

- sign in on the real website and complete any cloudflare verification normally.
- the app does not bypass cloudflare or automate website sign-in.
- this is an unofficial fan-made application.
