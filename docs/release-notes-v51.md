# Triangulet Plus v51

## Cloudflare challenge handling

- Recognizes additional common Cloudflare browser-check page text, including "Checking your browser" and "Verify you are human".
- Inventory sync now explicitly opens the shared 15-minute circuit breaker when it receives a challenge response, rather than reporting it as a generic HTTP error.
- Capsule loading also opens the shared circuit breaker if a challenge reaches that response path.
- Clarifies that browser verification may not grant clearance to the app's separate HTTP requests and that the app does not bypass Cloudflare.
- Adds targeted regression tests for alternate challenge pages and inventory request suppression.

## Important

This release improves detection and prevents repeated requests while the challenge is active. It does **not** bypass Cloudflare or guarantee the site will allow app requests after browser verification. The server must allow the app's requests for capsule loading and inventory sync to work.
