# Triangulet Plus v89

## Fixes
- Fixed saved-credential autofill after website login redirects by setting the WebView page nonce at the time the verified Triangulet page is evaluated, not only during document initialization.
- Added a regression test covering credential nonce availability on the login page.
- Retained the v88 session-resume and Start retry behavior for automatic relogin.

## Verification
- Windows CI runs the website bridge, login, opener, and updater regression tests and builds the portable executable and installer.
- macOS CI compiles the app and runs updater asset tests.
- Live website sign-in, interactive Start clicks, and code signing must be verified separately; CI cannot simulate the real website or Windows GUI.
