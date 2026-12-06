# Triangulet Plus v102 implementation plan

This is a Windows-only release. Do not publish a v102 tag or release until the CEF backend, engine selection, updater behavior, and Windows runtime checks are complete.

## Required scope

- Add a genuine Chromium Embedded Framework (CEF) backend for Windows.
- Keep the existing WebView2 backend available.
- Add a persisted browser-engine setting with WebView2 and CEF choices.
- Preserve the current browser bridge contract, including session detection, credential autofill, relogin, opener script injection, pull events, and Start/Stop acknowledgement.
- Package all CEF runtime files and subprocess support required by the selected CEF distribution.
- Stop producing macOS release artifacts. Existing macOS releases remain available, but no new macOS update packages are published.
- Ensure non-Windows builds do not select Windows-only release assets.
- Keep the updater's SHA-256 validation and previous-version support intact.

## Implementation gates

1. Select and pin a maintained Go/CEF integration and a matching CEF binary distribution. Verify license, Windows x64 support, runtime requirements, subprocess model, and packaging layout before adding dependencies.
2. Implement the CEF backend behind the existing browser lifecycle boundary. Do not duplicate or weaken the login/session/opener bridge behavior.
3. Add engine setting persistence, migration defaults for existing installations, and UI selection.
4. Add tests for engine config migration, updater platform asset matching, and browser lifecycle/bridge behavior.
5. Add a Windows-only v102 workflow. It must not be triggered by generic source changes or any v100 release-notes path. It must not build or upload macOS artifacts.
6. Run the full Go test suite, build both engines on Windows, inspect the packaged CEF runtime, and verify the installer/updater path.
7. Perform a Windows runtime smoke test: launch, choose each engine, sign in, allow session detection, confirm the opener UI injects, click Start, observe a running heartbeat, stop, and verify relogin resumes only when it was previously running.
8. Check code-signing configuration. Report signing accurately; never claim a signature unless the executable's Authenticode signature verifies.

## Release rule

Only after all gates pass may the v102 workflow publish the Windows installer, portable executable, and Windows ZIP. Never overwrite v101 or publish a partial/fake CEF implementation as v102.
