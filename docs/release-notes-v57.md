# triangulet plus v57

## windows

- makes the real triangulet website the only capsule-opening host in the windows app.
- runs the original capsule opener script inside the signed-in website page.
- reads the current `triangulet.tokenraw` value for every request instead of keeping the token from startup.
- when the site returns an http 400 response that clearly asks for a session reset or says the opening limit has been reached, stops and opens `/logout`.
- leaves unrelated http 400 responses alone.
- removes the old native background opener path so it cannot compete with the website script.
- changes the tray menu and native start control to open the website.
- keeps the website window in the system tray when its close button is used.

## mac

- includes app bundles for intel and apple silicon.
- keeps the existing local dashboard and app-side opener. the embedded website opener is windows-only in this release.

## notes

- sign in on the real website and complete any cloudflare verification normally.
- the app does not bypass cloudflare or automatically enter your password on the website.
- this is an unofficial fan-made application.
