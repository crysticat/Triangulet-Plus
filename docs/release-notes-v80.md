# Triangulet Plus v80

- Fixed website saved-login autofill so it detects Triangulet's password form even when the site uses a login route other than `/` or `/login`.
- Added support for the site's username autocomplete field when locating the name input.
- Kept saved username and password in the existing local protected configuration; the updater replaces the executable and does not intentionally clear login settings.
- Added regression tests for the expanded login-form detection and v80 updater asset names.

Windows and macOS packages are built by the v80 release workflow.
