# Triangulet Plus v94

- Automatic website session renewal now waits one second before navigating through the site's logout page.
- The logout-to-login redirect waits one second.
- Saved credentials are entered with one-second pauses between username, password, and the real sign-in button.
- After a successful sign-in returns to `/stats`, the opener waits one second for the page and controls to settle, then resumes if it was running before renewal.
- Preserves the existing opener, dashboard, themes, updater, and release assets.
- Cloudflare verification remains manual.
