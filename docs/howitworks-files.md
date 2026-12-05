# source and file-by-file companion guide

This appendix expands the source map in [`howitworks.md`](howitworks.md). It is meant to answer “where should I look?” and explain the role of the visible repository files without copying source code into documentation. The repository changes over time. Treat paths and descriptions here as a map to verify against the checked-out tree, not as a promise that a file has not moved or changed since this appendix was written.

> **Inventory note.** GitHub's directory listing for `src/` was paginated and the first returned page indicated more entries. This appendix therefore documents the files surfaced in that listing and the key files inspected for the guide, but cannot truthfully claim to enumerate every file in the repository. Use `git ls-files` locally for a complete inventory. Individual one-line descriptions below are intentionally conservative where only the filename and its neighboring code were inspected.

## 1. How to read the map

The main application is a Go `main` package under `src/`. Many files are not separate packages; they contribute declarations and functions to the same compiled program. A file ending in `_windows.go` is selected by Go for Windows, and explicit `//go:build windows` constraints make that intent visible. Files ending in `_other.go` generally provide a non-Windows counterpart. A `_test.go` file contains Go tests and is not included in the shipped executable.

The `src/installer` directory has its own `go.mod`, so it is a separate Go module and build target. Do not assume that `go test .` at the root module tests that installer; inspect the workflow and run the installer module checks separately when modifying it.

The UI, the operating-system integration, the game website, and the updater are distinct layers. A function with “Start” in its name can belong to the legacy native loop, website page script, a UI action, or a startup task. Search callers before drawing conclusions about which path is active on a given operating system.

## 2. Top-level repository files and directories

### `README.md`

The user-facing project introduction: product summary, warnings, features, downloads, and build notes. The README intentionally uses a lowercase visual style. Keep it aligned with actual platform capabilities and the current release process. The README points readers to the main how-it-works guide.

### `LICENSE`

The repository-level project license. This is separate from licenses for bundled fonts and third-party code. When adding or redistributing assets, inspect their own license notices rather than assuming the repository license covers them.

### `.gitignore`

Excludes generated or local-only artifacts from version control. Check it before adding build outputs or signing material. Do not use ignore rules to conceal source changes or required release files.

### `appicon.png`

A top-level application image asset. The source tree also includes icon-related assets and generated Windows resource output. If changing branding, check both source and generated-resource paths and rebuild instead of committing stale output.

### `.github/`

GitHub Actions workflow and repository automation configuration. There have been version-specific release workflow files in the tree. Do not infer the active workflow from an older filename; inspect the workflow triggers and the current default branch. A workflow triggered by a version bump may publish artifacts, so separate ordinary code review from an intentional release.

### `docs/`

Human-readable project documentation, screenshots, release-note files, and Cloudflare Worker relay examples. `howitworks.md` is the high-level guide; this appendix is its detailed source-oriented companion. Files named `release-notes-vNN.md` explain the matching release where present. The GitHub Release body is also useful and can differ in formatting or completeness from a repository note.

### `signing/`

Signing documentation and PowerShell helpers. These scripts require a signing certificate controlled by the publisher. They do not mean release CI automatically signs artifacts. Never commit a private PFX, private key, or signing password.

### `src/`

Main application source, tests, embedded assets, HTML/JavaScript, and build tools. It has a Go module file, platform-specific implementations, and a sizeable test suite.

## 3. Application core and lifecycle

### `src/go.mod`

Declares the Go module and language/toolchain dependencies for the main application. Dependencies are resolved from this module. The installer module has its own module file.

### `src/main_windows.go`

Windows process entry point and operating-system lifecycle. The inspected version handles command-line modes, locks the main goroutine to its OS thread for native Windows calls, initializes the single-instance mutex, builds the Hub, starts the browser bridge, creates the tray window/icon, starts the dashboard and monitoring, and shuts down background tasks. It is the best place to understand how Windows-only services are wired together, but many functions are implemented in sibling files.

Important reading points include the `--browser` helper process mode, `--headless` compatibility behavior, `--updated` mutex handoff, startup registration, WebView launch, and the explicit comment that the website owns capsule opening on Windows. Do not add a second native opener start here without a clear architecture decision.

### `src/main_other.go`

Non-Windows process entry and setup. Read this alongside `webui.go`, platform stubs, and the release packaging instructions. It determines how the non-Windows dashboard and engine are started; do not infer its details solely from Windows code.

### `src/core.go`

Shared configuration types, app state, token parsing/metadata helpers, HTTP transport use, challenge/auth/session error classification, inventory/capsule loading, the historical native opening loop, snapshots, and supporting formatting. This is a central file, so edits need especially focused tests and review.

The config struct is also a persistence contract: JSON field names, defaults, and migration behavior affect existing installations. `App` has mutable state protected by a mutex. The `Snapshot` type is a model-to-view boundary. The native loop has lanes, backoff, coin accounting, and pull recording; these internals should not be confused with the current website page loop used on Windows.

### `src/hub.go`

Coordinates primary app state and the older worker model; starts monitoring; synchronizes settings and targets; collects pull data; calculates dashboard snapshots; and owns shared update, history, odds, and alert state. `StartMonitoring` is deliberately distinct from starting the retired native opener. When studying it, trace the `onPull` hook, supervisor tick, worker filling, snapshot creation, and shutdown together.

### `src/sync.go`

Supporting synchronization operations between the app and remote account state. Inspect callers and request implementation before changing refresh cadence or interpreting a refresh as an opening event.

### `src/boot.go`, `src/boot_windows.go`

Startup/boot orchestration and Windows-specific startup behavior. The boot-time process and normal tray process have distinct roles and handoff rules. Changes should be tested for duplicate instances, data-directory selection, and clean takeover.

### `src/accounts.go`

Saved-account handling and account selection helpers. It operates on account configuration and should preserve the secret-storage boundary. Avoid logging submitted passwords or copying them into general-purpose status objects.

### `src/auction.go`

Auction-related operations and associated Hub-facing behavior. Validate amounts and item ownership at the action boundary; a dashboard value is user input, not proof the server will accept a listing.

### `src/speed.go`

Speed/mode normalization and related setting interpretation. Normalization is important for compatibility because old configuration names can persist across upgrades. Confirm how values are mapped before changing UI labels.

## 4. Website browser and bridge files

### `src/CapsuleOpener_MENU.js`

The website-page opener and compact page UI. It reads a current website token from the same-origin cookie or page variable, loads capsule options, tracks running state, handles UI controls, posts opening requests, and reports valid pulls and state to bridge callbacks. It queues capsule/running commands that arrive before controls are ready, bounds the on-page log, and manages resume intent around site session renewal.

When touching the loop, preserve a genuine `await` on each iteration through network or timer work. A branch that spins without yielding can starve the browser event loop. When touching session markers, verify both cases: a running opener resumes after intended renewal, and explicit Stop removes the marker so it does not restart against the user's choice.

### `src/browser_bridge_windows.go`

Windows-only localhost bridge. It creates a loopback listener and random per-launch key; queues browser jobs; tracks pending request results; receives session, status, and pull events; enforces request-size/time limits; checks the credential origin/nonce path; routes eligible first-party requests through the WebView; and waits for a new heartbeat to confirm Start/Stop.

This file is security-sensitive. Keep the listener loopback-only, protect the key, restrict host/navigation, bound all payloads, and keep fresh-status confirmation. A bridge acknowledgment can mean “queued,” not “the opener now runs.”

### `src/browser_windows.go`

Windows WebView2 process and website-window integration, including browser launch, navigation and JavaScript integration. Read alongside `main_windows.go` and the bridge. The visible website must remain user-controlled and challenges must remain manual.

### `src/browser_other.go`

Non-Windows implementation or stubs for browser-specific operations. Its purpose is to let shared code compile or provide platform-appropriate behavior where the embedded WebView is absent. Check the function bodies before asserting feature equivalence.

### `src/browser_bridge_windows_test.go`

Tests for the Windows bridge's local protocol and relevant state transitions. Tests can validate handlers and fake requests, but cannot fully emulate a live WebView2 control or website.

### `src/browser_renewal_windows_test.go`

Regression coverage for Windows browser session renewal behavior. Use it when changing navigation, credential filling, resume intent, or renewal ordering.

### `src/browser_session_test.go`

Tests around browser session availability and its interaction with shared app behavior. Keep the distinction between browser transport readiness and authenticated session readiness.

### `src/token.user.js`

Historical or optional userscript support for token transfer in releases that provide it. It is not the same mechanism as the current Windows page-integrated session. If modifying, audit origin restrictions, local destination, opt-in setting, and whether current UI still exposes the feature.

### `src/tokenserver.go`

Local token-transfer server functionality used by token pickup flows. Treat it as sensitive: bind narrowly, validate the sender/origin as implemented, avoid accepting arbitrary values, and never log raw tokens. Confirm whether the active platform/UI still uses it before extending the feature.

### `src/clipwatch.go`, `src/clipwatch_windows.go`, `src/clipwatch_other.go`

Clipboard watching abstraction and platform implementations. Clipboard pickup is security-sensitive because users copy many kinds of text. Preserve explicit opt-in/disable behavior and narrow token recognition. Platform stubs should make unsupported behavior explicit.

### `src/clip_windows.go`

Windows clipboard access helpers. Native clipboard APIs have ownership and lifetime rules; always close/unlock resources correctly and handle unavailable clipboard state without blocking the UI.

## 5. UI, drawing, and assets

### `src/scene.go`

Version constant, tab names, mode-to-index mapping, and scene composition. `DrawScene` builds the common native layout and returns a `Frame`. The scene layer is intended to be portable and does not itself perform Windows API work.

### `src/views.go`

View-specific rendering for tabs and content. Keep calculations/UI text aligned with `Snapshot` fields. Avoid side effects during rendering; actions belong in event handlers, and state updates should flow through the Hub.

### `src/settings_view.go`

Settings-page rendering and controls for the native dashboard. When adding settings, connect display/input to a validated model setter, config persistence, and snapshot state. A visible control alone does not make a setting operational.

### `src/ui.go`

UI data structures and animation/state helpers for drawing, including hit areas, text commands, edit areas, and UI animation state. The renderer aims for a clean, flat appearance and avoids continuous repaint when hidden. Focus and hit-testing bugs often originate at the boundary between this layer and Windows input code.

### `src/gfx.go`

Basic graphics primitives and canvas operations used by the native renderer. Changes can affect every view, clipping, alpha, and pixel output; validate the full scene and not only one screen.

### `src/panel_windows.go`

Windows native panel/window behavior and connection to the UI scene, input, and painting. This file complements the platform-neutral scene builder. Test resize, restore, focus, text entry, mouse hit testing, and hidden-window behavior on Windows.

### `src/popup.go`, `src/popup_windows.go`

Popup/tray menu behavior and Windows-native popup implementation. Keep menu command IDs consistent with dispatch code. A tray menu should not accidentally launch duplicate browser processes or bypass the main lifecycle.

### `src/logo.go`, `src/iconimg.go`, `src/trianimg.go`, `src/appicon.png`, `src/triangulet-logo.png`

Branding, icon conversion/loading, and collectible image support. The Go files likely convert or embed pixels/images for the UI and tray. Confirm generated resource paths and licenses before replacing artwork. Do not assume image presence means every item has an image; placeholder behavior matters.

### `src/nunito_font_windows.go`

Windows font integration for the Nunito typeface used in earlier visual work. The exact font in use can vary by current UI version and build configuration; check embedded assets and call sites before changing font documentation.

### `src/assets/`

Bundled fonts and accompanying license notices, including Titan One-related material in the inspected tree. Font binaries may be downloaded or generated in CI rather than committed. Preserve license files and check the active workflow's retrieval/build steps.

## 6. Data, calculations, and persistence files

### `src/history.go`

History aggregation and persistence. It supports time-bucket summaries used by history charts. Treat bucket format as an on-disk compatibility contract. Write tests for time boundaries, missing data, and migration behavior.

### `src/pulllog.go`

Pull-event log storage, formatting, and export behavior. Keep line/record size bounded where appropriate and do not include credentials. “Recent rare log” and full CSV history can be different products; document the actual filter and retention.

### `src/odds.go`

Odds-related data structures and calculations, including persisted observations or the relationship between advertised and measured odds. Statistical output must identify sample size and avoid implying that historical frequency guarantees future outcomes.

### `src/hunt.go`

Ranking and assignment support for capsule hunting. It connects capsule choices, odds, worker spread, optional missing-item focus, and available inventory. Keep deterministic ranking rules testable and clarify tie behavior.

### `src/least.go`

Least/Wish target selection support. It compares owned quantities, handles missing items and tie choices, and maps selected trians back to capsules. Test empty inventory, empty wishlist, duplicate/case-variant names, unknown mappings, and stable ties.

### `src/eta.go`

ETA and collection completion estimates. It converts remaining items, odds, configured cost, and observed rate into estimates. State assumptions in UI and tests; zero/unknown rate should not produce misleading time values.

### `src/downtime.go`

Parsing and evaluation of recurring pause windows. Keep timezone/local-time expectations explicit. Test malformed input, boundary times, intervals crossing midnight, and daylight-saving transitions where relevant.

### `src/rarities.go`

Rarity metadata/constants or display ordering shared by the app. Avoid scattered independent rarity lists that can diverge between native UI, HTML, page JavaScript, and tests.

### `src/chroma.go`

Chroma-related tracking or image/rarity handling. Read its callers to understand how the best/rarest result is retained; don't assume all rare-result logic belongs here because Mystical and Unique handling can be separate.

### `src/measure.go`

Measurement support, likely for performance/test or request timing. Verify what it measures and how output is used before interpreting it as server capacity. A client measurement is observational, not permission to increase concurrency.

### `src/summary.go`

Hourly or periodic summary generation and dispatch. Keep summaries derived from recorded local data, avoid blocking the opening path, and ensure the time window does not double-count after restarts.

### `src/keepawake.go`, `src/keepawake_windows.go`, `src/keepawake_other.go`

Shared keep-awake control and platform-specific implementation/stub. The feature prevents system sleep while active, not necessarily display blanking. Ensure the OS request is released on Stop/shutdown and unsupported systems fail safely.

### `src/backup.go`

Encrypted portable backup format, key derivation, encryption/authentication, and import/export helpers. It uses a version/magic marker, random salt and nonce, PBKDF2-SHA256, and AES-GCM. The backup format is a compatibility boundary. Do not change framing or KDF parameters without versioning and migration tests.

### `src/secret.go`, `src/secret_windows.go`, `src/secret_other.go`

Shared seal/unseal interface and platform-specific secret protection. The common layer marks protected values and migrates legacy plaintext values when possible. The OS-specific files decide what protection is available. Tests should verify the marker flow and failure cases without requiring a real user secret.

### `src/debuglog.go`, `src/diag.go`

Debug export and diagnostic/report assembly. Treat these as privacy boundaries. Redaction should happen before copying/exporting, and tests should include token/password-like strings and unusual formatting. Avoid adding request headers or full response bodies without a clear need.

### `src/performance_guide.go`

User-facing performance measurement guidance. It should encourage measuring normal behavior, comparing timings, and respecting service feedback—not replaying requests, bypassing controls, or sharing authentication data.

## 7. Notifications and integrations

### `src/discord.go`, `src/discord_windows.go`, `src/discord_other.go`

Shared Discord integration and platform-specific Rich Presence support or fallback. Optional integrations must not prevent startup if Discord is absent. Keep IPC work outside critical UI and pull-processing paths.

### `src/webhook.go`

Client-side alert relay request logic. It should not contain a Discord webhook secret. Keep payload filtering consistent with release policy (Mystical-only from v75) and validate relay responses without leaking private endpoint data.

### `src/ntfy.go`

Phone notification delivery support. User topic names may be private. Validate user settings, use bounded network timeouts, and do not block opening on notification latency.

### `docs/cloudflare-discord-relay-v71.js` and `docs/cloudflare-discord-relay-v75.js`

Examples/source for Cloudflare Worker relay versions. The v75 release changed the filter to Mystical-only and required the deployed Worker to be updated separately. Store the webhook in a Worker secret named `DISCORD_WEBHOOK_URL`; never substitute a real webhook in a checked-in file. A local Worker source change does not deploy itself.

## 8. Updating and operating system support

### `src/update.go`

Release API structures, version parsing/comparison, repo fallback, latest and previous-release discovery, host restrictions, bounded downloads, digest/checksum validation, executable checks, update status, and handoff orchestration. Tests can swap the API endpoint to a fake server. Keep downloads constrained to expected GitHub hosts and avoid executing a file before validation.

### `src/update_plat_windows.go`, `src/update_windows.go`

Windows asset recognition and update application. The installed binary may need a helper/installer and process exit before replacement. Treat single-instance mutex coordination as part of the update protocol, not an incidental UI detail.

### `src/update_plat_other.go`, `src/update_apply_other.go`

Non-Windows asset selection and installation/relaunch behavior. Verify per-architecture asset names and app-bundle behavior with a real package. Build success alone does not validate Finder launch, permissions, or signing status.

### `src/update_test.go`, `src/update_windows_test.go`

Updater and platform-specific regression coverage. Keep expected version values derived from the app version helpers where possible. Tests should cover unsafe URLs/redirects, bad digests, wrong asset names, downgrade choice, and install errors.

### `src/installer/main.go`

Separate Windows installer entry point. The installer is responsible for a narrowly defined installation/update operation and should preserve existing user data. Because it is a separate executable, test its module, arguments, file replacement, failure cleanup, and launch behavior separately from the main app.

### `src/installer/go.mod`

Installer module declaration. Dependency and Go version changes should be coordinated with the release workflow and installer build command.

### `src/tools/genres.py`

Build-time resource generator for Windows icon/version resources. The script may create generated files or depend on image libraries. Run it from the documented working directory with the intended version. Since generation may clean outputs, regenerate before packaging and do not rely on stale local artifacts.

## 9. Test-file map

A test's filename usually identifies its subsystem, but inspect the test body for precise behavior. The following files appeared in the source listing:

- `accounts` tests or account-specific checks: verify selection, add/remove, and persistence behavior.
- `auction_test.go`: auction input/behavior checks.
- `auth200_test.go`: auth-failure recognition when the HTTP response status alone looks successful.
- `backoff_test.go`: error delay/backoff behavior.
- `backup_test.go`: encrypted backup round trips and invalid input.
- `boot_test.go`: startup/boot behavior.
- `browser_bridge_windows_test.go`: bridge handler and state tests.
- `browser_renewal_windows_test.go`: renewal regression coverage.
- `browser_session_test.go`: session readiness behavior.
- `clipwatch_test.go`: clipboard-token recognition and watch behavior.
- `cloudflare_test.go`: challenge classification and cooldown protections.
- `core_test.go`: core config/request/state invariants.
- `customtheme_test.go`: custom-theme parsing, registration, and persistence behavior.
- `downtime_test.go`: recurring pause parsing/evaluation.
- `eta_test.go`: estimate edge cases.
- `hub_test.go`: Hub coordination and snapshot behavior.
- `keepawake_test.go`: keep-awake state and platform abstraction.
- `least_test.go`: Least/Wish target selection.
- `login_test.go`: login response/form helper behavior.
- `performance_guide_test.go`: user-facing measurement guidance constraints.
- `popup_preview_test.go`: popup/menu preview or rendering behavior.
- `pulllog_test.go`: log formatting/persistence behavior.
- `scene_test.go`: scene composition and UI model rendering.
- `secret_test.go`: local secret marker/seal behavior.
- `summary_test.go`: periodic summary behavior.
- `theme_presets_test.go`: exact built-in theme list and legacy mapping.
- `update_test.go`: release parsing/download policy.
- `update_windows_test.go`: Windows update platform logic.
- `webhook_test.go`: relay filtering and alert payload expectations.
- `webui_test.go`, `webui_only_test.go`: HTML dashboard server and platform-specific checks.

This list is based on the visible directory listing and should be reconciled with `git ls-files 'src/*_test.go'` before planning test coverage. Tests are documentation of intended invariants; update them when intended behavior changes, not merely to make a failing test pass.

## 10. Repository files that need special care

### Persistent identifiers

The legacy app data folder name, Windows mutex, config JSON keys, release asset names, and backup magic header are all effectively public interfaces to existing installations. A rename can break upgrades even when source still compiles. Before changing one, plan compatibility and add a migration test.

### Generated files

Generated icons, version resources, app bundles, and downloaded fonts can differ by platform or build. Check whether a file is source, generated output, or a release artifact before editing it. Generated binaries normally belong in the release, not source control.

### Embedded files

The HTML dashboard is embedded by Go and is expanded with JSON/catalog substitutions. A placeholder name such as `__TRIANS__` is part of that handoff. If changing embedded HTML tokens or generation order, update the Go substitution code and tests together.

### Platform stubs

A stub keeps common code buildable on a platform without a given capability. Returning a harmless false/error is different from providing the feature. Make the UI reflect support accurately and avoid a stub that silently reports success for an operation that did nothing.

## 11. Practical source-navigation recipes

### Trace a dashboard action

Start with the action ID in the view/scene or DOM handler. Find the Windows message or `/api/do` route that receives it. Follow the call to a Hub/App method. Identify the config/state mutation and persistence. Then inspect the next `Snapshot` and render path. For website commands, continue through the bridge job and page-side command handler until the new heartbeat or pull event returns.

### Trace a setting

Find its `Config` field, default, normalization/migration, setter, UI control, snapshot field, and persistence. Search all occurrences of its JSON tag. If it affects an active browser script, trace how the value reaches the page and whether it is applied to an already-running opener.

### Trace a release asset

Find asset creation in the workflow, asset name matching in `update_plat_*.go`, and tests that assert names. Then check updater digest/size validation and platform apply code. A mismatch at any point can leave an asset published but undiscoverable or discoverable but unusable.

### Trace a credential boundary

Start with the config field and `sealConfig`/`openConfig`, then platform protection, bridge credential callback, exact-origin/nonce verification, and the real website form interaction. Confirm no step logs or serializes the secret to unrelated endpoints. Use fake values in tests.

### Trace a pull metric

Follow the valid page response to `bridgeReportPull`, the bridge pull handler, `Hub.onPull`, persistence helpers, snapshot assembly, and view rendering. Determine which counters are session-only and which survive restarts. Avoid double-counting if a pull event is retried or a callback is invoked twice.

## 12. Data-flow contracts

The following contracts are more important than exact function names because they explain why the layers are separated.

### UI-to-model contract

The UI sends a user intention, such as selecting a theme or asking to stop. The model validates and stores the intention. The snapshot reports current state. The renderer displays that state. Do not let a button's optimistic visual state become the source of truth for a remote action.

### Page-to-native pull contract

The page reports a successful result using the minimum fields needed for local accounting. The native app treats the event as an observation of a page result, not a credential. If reporting fails after the website succeeded, the page still has its result; logging can note the sync issue. If result parsing fails, do not synthesize a success.

### Native-to-page command contract

A command has an identifier and a constrained type. The page either applies it, queues it until initialization completes, or rejects it. For stateful commands, the app verifies the result with a fresh heartbeat. A queued command must not be confused with an applied command, especially when Start and Stop race.

### Persistent-config contract

Config is local user data, loaded with defaults for absent keys and normalized for legacy values. Saving should preserve unrelated fields. Migration should be idempotent: reopening the app should not repeatedly mutate a setting or lose an account. When adding a field, test both fresh config and config from an older version.

### Update contract

The metadata says which artifact is intended; the digest/size checks verify downloaded bytes against metadata; the executable test verifies basic platform format; the platform handoff replaces or installs; startup shows the version actually embedded in the binary. All of these must agree. Release notes should describe the artifact that was actually built.

## 13. Further engineering guidance

### Keep hot paths small

The open-response path should do essential validation and capture a compact event. Rendering large lists, network inventory refresh, webhook delivery, and file writes can be scheduled separately when safe. The queue must be bounded and must have a deliberate full-queue policy. Dropping a successful pull silently is worse than a controlled fallback to synchronous recording.

### Keep periodic work coordinated

The supervisor periodically refreshes state, checks updates, samples rates, flushes data, and supervises workers. Each task needs an explicit cadence and an overlap policy. A slow refresh should not spawn unlimited overlapping copies. Track “busy” state under the appropriate lock and use cancellation/shutdown signals where practical.

### Keep user intent higher priority than automation

Auto-open is a preference. Resume-after-renewal is a remembered run intent. Explicit Stop is a direct command. Model these separately so an old persisted marker cannot override a new Stop. Clear temporary state on successful application or explicit cancellation, and test navigation races.

### Preserve transparency

A user should be able to tell whether the app is idle, opening, paused by scheduled downtime, waiting for sign-in, blocked by a challenge, updating, or stopped after an error. Do not collapse all states into a single “failed” label. Do not claim a challenge is solved, a token is valid, or a Start succeeded without evidence.

### Respect service limits

Do not treat workers, delay, or “test limits” as a way to evade service controls. Measurement should use ordinary user-authorized behavior and stop when the service signals rate limiting or blocking. No performance claim should exceed what repeatable, ethical measurements support.

## 14. Documentation maintenance rules

When code changes, update the relevant explanation and release notes. The guide should describe behavior from the current source, not a prior conversation or a once-true release. Use “historically” for retired behaviors. Put uncertain or unverified statements in a caveat rather than presenting them as fact.

A useful documentation edit answers four questions:

1. What does the user observe?
2. Which subsystem owns the behavior?
3. What conditions or failures change the path?
4. What evidence verifies it, and what remains manual?

Avoid pasting huge source excerpts into documentation. Explain contracts and link readers to the real files instead. Long docs are only useful when accurate, navigable, and updated along with code.
