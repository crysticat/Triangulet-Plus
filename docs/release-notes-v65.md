# Triangulet Plus v65

- Refreshes the signed-in Triangulet website session after 59 minutes 30 seconds and uses the app's saved login to sign in again.
- Remembers whether the website opener was running and resumes it after the session refresh.
- Makes the website opener delay configurable from the dashboard and applies changes to the live opener.
- Fixes dashboard Start so it loads and selects a capsule when no target is saved, then waits for the website opener to confirm it started.
- Shows total capsules opened in a cleaner Discord Rich Presence.
- Includes Windows and macOS release builds.

The website controls its own login and may still require a manual Cloudflare verification. Browser timers are approximate, so a delay such as 0.01 ms is a requested value, not a guaranteed interval.
