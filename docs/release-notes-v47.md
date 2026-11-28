## Triangulet Plus v47

**Fixed**
- **Wrong message when the site's Cloudflare check blocks the app.** Any HTTP 403 was reported as "Token rejected or expired", even when a fresh token was fine and Cloudflare's "Just a moment" page was what answered. The app now says "Cloudflare is blocking the app's requests (not your token)", stops cleanly instead of asking you for new tokens, and does not keep retrying.

**Download**: Windows `TrianguletPlus-Setup-v47.exe` (installer) or `TrianguletPlus-v47.exe` (portable), Mac `TrianguletPlus-Mac-v47.zip`. Also upload the `TrianguletOpener-v47.exe` / `TrianguletOpener-mac-*-v47` copies so older versions can auto-update.
