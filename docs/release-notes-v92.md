# Triangulet Plus v92

## Fixes
- Stop the native dashboard from continuously repainting at 30 FPS solely because the opener is running. The running state no longer forces perpetual animation; the UI redraws for actual transitions and data changes, reducing whole-window flicker.
- Route dashboard Start/Stop requests through the website opener's real Start and Stop button click handlers. Keep requests pending until the capsule and controls are ready, and only confirm the requested state after the website reports it.
- Keep repeated Stop requests idempotent so a stale dashboard command does not produce duplicate transitions.

## Verification
- Windows build and bridge/opener regression tests run in GitHub Actions.
- macOS build and updater asset tests run in GitHub Actions.
- Live website Start click-through, updater execution, and automatic code signing require separate runtime verification.
