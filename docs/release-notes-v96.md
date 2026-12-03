# Triangulet Plus v96

- Fixed pack opener auto-resume during both manual/session-error relogins and the app's scheduled token renewal.
- The opener now persists its running intent in same-origin sessionStorage during its active heartbeat so the login renewal flow can restore the Start state reliably.
- Explicitly stopping the opener clears the saved resume intent to prevent unwanted auto-start after a user stop.
- Added a regression test for persistence and clearing of the resume marker.
- Keeps the v95 immediate Start-before-dashboard-refresh behavior and existing app features.
- Cloudflare verification remains manual; automatic code signing is not configured in the release workflow.
