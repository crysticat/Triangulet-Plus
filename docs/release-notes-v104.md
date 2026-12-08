# Triangulet Plus v104

Bug fixes on top of v102 (this release also carries everything from v101).

- Automatic sign-in no longer gives up while you finish the site's own verification. If the Login button stayed disabled (for example until you completed a Cloudflare check on the page), each pass counted as one of the three sign-in attempts even though nothing was sent, so all three were gone within seconds. A pass that sends nothing now gives its attempt back and waits 5 seconds before filling the form again, so your own typing is not overwritten either.
- The website opener now backs off after every kind of failed open, not only 403, 429 and server errors. An expired login (401), other client errors, network errors and unexpected replies used to be retried every millisecond; they now wait 1 second, doubling up to 64 seconds, and the wait honours the site's Retry-After header. The log line says how long it will wait.
- Stop and Start now clear that wait, so pressing Start again no longer sits idle for up to a minute. Clearing the selected capsule while the opener runs no longer floods the log.
- Cloudflare "access denied" and "you have been blocked" pages (Attention Required, Ray ID, error 1020) are recognised as a Cloudflare block in both the app and the website script, instead of being mistaken for an expired login and causing repeated log-out and log-in cycles. This does not solve or hide Cloudflare's check.
- Added tests for the sign-in attempt count, the backoff, the loop never spinning without a capsule, and the Cloudflare block-page markers. The new tests also pass with Windows line endings.
- The v104 release workflow can also be started by hand from the Actions tab, and an archived v85 workflow file with a duplicate key was repaired.

Cloudflare verification and actual Start-button and login interaction still require a real Windows machine with the live website; CI cannot verify those interactions. Automatic code signing is not configured in the release workflow.
