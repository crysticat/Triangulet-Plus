# Triangulet Plus v56

## Windows
- Website-based capsule opener remains the primary app window.
- Sign in to Triangulet in the embedded WebView and let the bundled original opener script run in the authenticated page context.
- Closing the website window hides it to the system tray; use **Exit** in the tray menu to quit.
- Includes the portable executable and installer.
- Fixes stale coin-balance reporting when the shared coin pool reaches zero.

## macOS
- Adds a macOS package for both Intel (x86_64) and Apple Silicon (arm64).
- The macOS build uses the existing native dashboard and opens it in your default browser; the Windows-only embedded WebView opener is not included on macOS in this release.
- ZIP includes both app bundles and an architecture-aware install.command.

## Notes
- Release CI skips the Windows multi-worker startup integration test that currently stalls on the hosted runner; the remaining Go tests are run.
- Complete any site sign-in or Cloudflare verification normally.
- This is an unofficial fan-made application.
