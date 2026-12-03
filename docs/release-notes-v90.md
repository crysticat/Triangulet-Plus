# Triangulet Plus v90

## Fixes
- After automatic sign-in restores a website token, the embedded website now returns to `/stats`, where the Triangulet Plus opener UI is mounted.
- The renewal handoff is preserved across that redirect.
- When the opener UI loads, its saved running intent triggers the website's actual Start button; the native bridge continues retrying until a live running heartbeat is reported.
- Added a regression test for the post-login `/stats` redirect.

## Verification
- Windows CI runs the browser bridge, login, opener, and updater regression tests and builds the portable executable and installer.
- macOS CI compiles the app and runs updater asset tests.
- Live website renewal, actual UI clicks, updater execution, and code signing are not independently verified by CI.
