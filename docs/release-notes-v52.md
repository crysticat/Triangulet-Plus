# Triangulet Plus v52

## Cloudflare retry and support diagnostics

- The app's Refresh action now allows a controlled manual retry after completing the website's Cloudflare check, even while the automatic 15-minute circuit breaker is active.
- If the endpoint immediately challenges the retry again, manual retries are rate-limited to one every 30 seconds; automatic workers stay paused to prevent request loops.
- A successful capsule or inventory refresh clears the stale Cloudflare notice.
- The error message no longer claims the token was accepted when the challenge response cannot validate it.
- Renames the diagnostics action to **Copy support report**.
- The support report includes app/version state, Cloudflare endpoint and HTTP status, detection time, cooldown remaining, and the latest 40 application log lines.
- Sensitive log lines and credential-like values are redacted before the report is copied.

## Important

This release does **not** bypass Cloudflare. It gives you a safe manual retry after website verification and better information when the server still returns a browser challenge. Browser clearance may not be shared with the app's native HTTP client.
