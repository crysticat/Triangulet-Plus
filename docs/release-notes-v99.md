# Triangulet Plus v99

- Fixed the website opener freezing the Triangulet page immediately on load: the stopped loop now yields to the browser event loop instead of spinning without a wait.
- While opening, the loop always yields between requests, even when the configured delay is sub-millisecond; a minimum 1 ms timer prevents page rendering and input from getting starved.
- Retains the configurable opener delay, Start/Stop bridge, and automatic resume behavior after token/session renewal.
- Keeps the previous-version picker and updater checksum validation, installer handoff, restart, and downgrade auto-update behavior.
- Regression coverage verifies the opener's running and idle loops yield safely, and release tests verify updater asset naming against the app version.
- Cloudflare verification remains manual. Automatic code signing is not configured in the release workflow.
