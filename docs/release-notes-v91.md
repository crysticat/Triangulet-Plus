# Triangulet Plus v91

## Fixed
- Fixed dashboard Start requests being acknowledged before the website opener actually entered its running state.
- Start requests remain queued until a capsule is selected and the opener controls are ready.
- The opener updates its actual running state directly instead of relying on a synthetic DOM button click.
- The dashboard waits for the website's live running heartbeat before reporting Start as successful, preventing false running/idle desynchronization.
- Fixed intermittent blank native UI labels after minimizing, restoring, or resizing the app. Labels are now drawn onto the live window during each paint instead of relying on a cached bitmap surface.

## Verification
- JavaScript syntax and website bridge/opener regression tests.
- Windows x64 executable and installer build.
- macOS Intel and Apple Silicon builds and updater asset tests.
