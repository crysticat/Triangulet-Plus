# v77

- Fixed the automatic website sign-in renewal flow around the one-hour token expiry.
- Persisted the renewal deadline across page reloads and the logout/login navigation.
- Uses the token's expiry when available and a 59-minute-20-second fallback when not.
- Starts a saved-login renewal when the opener receives an explicit unauthorized (HTTP 401/403) response or a recognized session-expired message.
- Avoids treating Cloudflare browser challenges as expired credentials; those checks remain manual.
- Added regression checks for renewal persistence, Start-button behavior, and v77 updater asset names.

The release workflow builds the Windows installer and portable app plus macOS packages.
