# Triangulet Plus v50

## Cloudflare challenge circuit breaker

- Detects Cloudflare's browser challenge before treating HTTP 403 as a bad token.
- Opens a shared 15-minute cooldown across all workers after the first challenge.
- Stops capsule opening and suppresses inventory sync/restart loops during the cooldown, preventing repeated blocked requests and noisy logs.
- Shows a tray notification and records the endpoint and cooldown in the debug log without logging token or password values.
- Login retry exits immediately when Cloudflare challenges the app.

## Important

This release does **not** bypass Cloudflare. A browser challenge must be completed in a supported browser flow; the site's browser clearance is not automatically available to the app's native HTTP client. The cooldown is a safety/recovery improvement, not a promise that the API will work while the challenge is active.
