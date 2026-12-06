# Triangulet Plus v101

- The website opener now backs off after every kind of failed open, not only 403, 429 and server errors. An expired login (401), other client errors, network errors and unexpected replies used to be retried every millisecond; they now wait 1 second, doubling up to 64 seconds. It also honours the site's Retry-After header, and the log line says how long it will wait.
- Stop and Start now clear the wait. Before, a long wait could not be interrupted, so pressing Start again could sit idle for up to a minute and the old failure count carried over. The wait is now checked every quarter of a second.
- Clearing the selected capsule while the opener is running no longer floods the log with "No pack selected" many times a second; the opener waits quietly until a capsule is chosen.
- Cloudflare "access denied" and "you have been blocked" pages (Attention Required, Ray ID, error 1020) are now recognised as a Cloudflare block, in both the app and the website script. Before, such a page could be mistaken for an expired login and send the site through repeated log-out and log-in cycles. This still does not solve or hide Cloudflare's check.
- Added tests for the backoff (first wait, doubling, Retry-After, 64 second cap, clearing), for the loop never spinning without a capsule or after a failure, and for the Cloudflare block-page markers.

Cloudflare verification and actual Start-button interaction still require a real Windows machine with the live website; CI cannot verify those interactions. Automatic code signing is not configured in the release workflow.
