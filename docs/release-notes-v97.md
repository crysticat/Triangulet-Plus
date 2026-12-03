# Triangulet Plus v97

- Fixed pack opener auto-resume during both manual/session-error relogins and the app's scheduled token renewal.
- The opener now persists its running intent in same-origin sessionStorage during its active heartbeat so the login renewal flow can restore the Start state reliably.
- Explicitly stopping the opener clears the saved resume intent to prevent unwanted auto-start after a user stop.
- Added a regression test for persistence and clearing of the resume marker.
- Keeps the v95 immediate Start-before-dashboard-refresh behavior and existing app features.
- Added a previous-version picker listing published releases with a compatible installer for this operating system.
- Older releases install through the existing updater checksum, executable validation, installer handoff and restart flow.
- Automatic updating is turned off when downgrading, so the app does not immediately upgrade itself back after restart; it can be re-enabled in Settings.
- Retains the v97 opener performance improvements and existing app features.
- Cloudflare verification remains manual; automatic code signing is not configured in the release workflow.
