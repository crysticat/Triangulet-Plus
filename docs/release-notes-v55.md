# Triangulet Plus v55

## Website-based capsule opener

- The app now opens the real Triangulet website in its embedded WebView as the primary window.
- Bundles and runs website opener' original `CapsuleOpener_MENU.js` in the signed-in page context after `triangulet.tokenraw` becomes available.
- Sign in and complete any Cloudflare check normally in the website window; the opener script waits for the page session instead of using a separate guessed token/API login.
- Closing the website window hides it while the browser process and app remain in the tray. Click the tray icon to bring the website back; use **Exit** in the tray menu to quit.
- The legacy native opener no longer starts automatically in the background.

## Credits and limitations

- The bundled opener script is the original script by [website opener](https://github.com/website openerfr/Triangulet), preserved in `src/CapsuleOpener_MENU.js`.
- Browser-based opener integration is Windows/WebView2-only.
- Cloudflare verification is not bypassed. If the site requires a check, complete it in the embedded website window.
