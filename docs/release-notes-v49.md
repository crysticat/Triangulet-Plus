# Triangulet Plus v49

## Debug logging and token troubleshooting

- Added an **Export debug log** button in Settings. It copies the app's existing `opener.log` to the Desktop as a timestamped v49 debug file and opens it.
- Logged manual token-paste attempts: whether clipboard text was received, whether it was accepted, and safe rejection reasons.
- Added login endpoint/status diagnostics, including whether a response contained a token and when Cloudflare challenged the request.
- Token values, passwords, and raw clipboard contents are never written by these new diagnostic events.

## Notes

- Windows x64 build is produced by GitHub Actions.
- Please attach the exported debug log when reporting a login/token issue. Review it before sharing and redact any private information.
