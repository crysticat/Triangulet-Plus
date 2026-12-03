# Triangulet Plus v93

## Start/Stop reliability
- Native Start and Stop commands now wait for a fresh website status heartbeat confirming the requested state. A queued bridge request is no longer treated as success.
- The opener serializes status reports and drops stale queued reports when a newer Start/Stop command changes the state.
- Dashboard commands use the same authoritative opener state transition as the website controls, without relying on synthetic DOM clicks.
- Stop aborts an in-flight browser request where possible and prevents further loop iterations from starting.

## UI flicker
- Removed continuous full-window animation while the opener is running. The dashboard redraws for actual transitions and data changes rather than pulsing indefinitely.

## Verification
- Windows JavaScript syntax, bridge/opener tests, and executable/installer builds run in GitHub Actions.
- macOS compile, updater asset tests, and Intel/Apple Silicon builds run in GitHub Actions.
- Live website Start/Stop click-through, updater execution, and automatic code signing require separate runtime verification.
