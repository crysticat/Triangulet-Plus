# Triangulet Plus v100

- Fixed custom themes falling back to dark: a saved custom theme stays selected while it is registered; deleting it still safely returns to dark.
- The previous-versions picker now paginates through the full GitHub releases history instead of stopping after the first 100 releases.
- Added exponential retry backoff for website opener failures including HTTP 403, 429, and server errors. The wait starts at 1 second and caps at 64 seconds; a successful response resets it. This reduces repeated requests during blocks and rate limits and does not bypass Cloudflare.
- Updated the pull log to include newly discovered Rare trians as notable entries, alongside Chroma, Mystical, and Unique pulls; new Common and Uncommon pulls remain excluded.
- Corrected stale tests for custom themes, the current config migration generation, legacy light-to-white theme mapping, platform-specific scene hit areas, and worker/coin-exhaustion fixtures (binding workers to the fake server, using its balance for exact exhaustion assertions, isolating unrelated inventory refreshes, and waiting for background login retries before resetting the shared test gate). The Paste token test now uses a closed local port and waits for background cleanup instead of touching the live game site.
- Fixed the v99 release workflow trigger so it only runs for its own release-notes file; later source pushes cannot rebuild and overwrite v99. The v100 workflow is similarly scoped to its v100 release-notes file.
- Pinned both CI build jobs and the module toolchain to Go 1.27.4. Dependency versions and checksums are locked in src/go.mod and src/go.sum; CI downloads and verifies them with go mod download and go mod verify instead of running go mod tidy during release builds.
- CI now runs the complete go test . suite on Windows and the Linux build host, plus JavaScript syntax checks and versioned Windows/macOS builds.

Cloudflare verification and actual Start-button interaction still require a real Windows machine with the live website; CI cannot verify those interactions. Automatic code signing is not configured in the release workflow.
