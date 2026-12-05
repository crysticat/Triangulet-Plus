# how triangulet plus works

A maintainer's guide to the product, its history, implementation, limits, and release process.

> **Scope and freshness.** This guide describes the repository snapshot whose `src/scene.go` identifies the application as v97 and the published release notes available through v97. Release history and code evolve; check the current files and GitHub Releases before relying on any version-specific detail. The document is intentionally extensive, but it is a guide and map, not a substitute for reading the code or testing a build. It does not claim that CI can verify behavior on the live game website.

## Contents

1. Purpose, vocabulary, and important limits
2. Product shape and platform differences
3. The codebase at a glance
4. A pull's lifecycle
5. Windows website integration and local bridge
6. The native application engine and Hub
7. Dashboard, state snapshots, and rendering
8. Collection, modes, odds, history, and estimates
9. Sessions, credentials, and privacy
10. Cloudflare and responsible failure handling
11. Settings, themes, data, and backups
12. Notifications and Discord integration
13. Updating and installation
14. Tests, verification, and manual QA
15. Release-by-release history, v34 through v97
16. Building and publishing a release
17. Maintenance checklist and troubleshooting
18. Glossary and subsystem index

---

## 1. purpose, vocabulary, and important limits

Triangulet Plus is an unofficial desktop companion for legacy Triangulet at `https://tri.pengpowers.xyz`. The game calls its collectible items trians and the containers capsules. Some historical notes use “pack” for capsule and “pull” for one successful opening. This guide uses those terms consistently:

- A **capsule** is a game container that can be opened.
- An **open** or **pull** is one successful result from the site's normal opening operation.
- A **trian** is the collectible returned by an open.
- A **session** is the site's authenticated browser state. It is not the same thing as the desktop app process or an opener run.
- A **worker** is an app-side engine instance used by the older native opener design. The current Windows website opener is a page script; do not assume the old native worker loop is the active Windows opening path.
- A **bridge** is the local, per-run communication channel between the native Windows app and its embedded website view.

The app combines a dashboard, local state and statistics, website session reuse on Windows, a JavaScript opener panel inside the website, notification options, and an updater. It is fan-made and is not affiliated with the game owner. Users act through their own account. The game service controls account access, opening limits, response times, and whether a request succeeds. The software cannot promise a particular speed, drop, reward, or uninterrupted session.

The most important product and maintenance boundary is straightforward: use the actual website and its ordinary sign-in and request behavior. Cloudflare verification remains a user task. The project must not solve, evade, disguise, or automate a bot check, and must not invent alternate access to the game. A blocked request is a site-side decision, not proof that a password or token is bad. Keep the error message truthful and stop unnecessary retries.

This text is meant to help someone orient themselves and safely maintain the repository. It is not permission to increase load on the service, defeat its protections, or violate its terms. A delay value is a requested client-side setting, not a guarantee of actual request cadence. Browser timers, the event loop, the network, server response time, and server limits all affect observed behavior.

### Naming history

The project began under the name Triangulet Opener. Version 43 adopted the Triangulet Plus name. Some executable names and the Windows data directory intentionally retain the older Opener spelling for compatibility. Avoid renaming persistent paths, mutexes, and updater-recognized assets as cosmetic cleanup: existing installations depend on them.

### What this guide does not establish

The source and release notes establish what the code intends to do. They do not prove that the current live game still uses the same endpoints or page structure. They do not prove a release has been tested on every Windows or Mac configuration. Automated builds cannot finish Cloudflare checks, exercise a real account, or validate every UI interaction in a real window. Mark unverified behavior as unverified.

---

## 2. product shape and platform differences

### Windows

The Windows desktop process owns a native dashboard and tray icon. It launches an embedded WebView2 browser to show the real Triangulet site. The website page owns its cookies, signed-in state, and challenge flow. The opener script is injected into the signed-in page, where it adds its own compact controls and issues the site's normal page-context requests. The Go app and the page communicate over a local bridge; the app can reflect the site's opener status, request commands, and incorporate pull results into local metrics.

The user may hide the website view while keeping the desktop app available. The tray icon can show or hide the browser/panel, and Exit stops the application. The app's dashboard is not the authority for whether an open succeeded: the website response is. Start and Stop commands are not considered complete just because a local bridge accepted them; the app waits for a fresh status report from the page.

The Windows integration involves native window and tray code, WebView2, a loopback listener, WebView callbacks, Go goroutines, and a JavaScript event loop. This is why a successful cross-compile is necessary but not sufficient evidence for user-visible behavior.

### macOS and other non-Windows builds

The non-Windows path is not a copy of the Windows embedded-WebView application. In the inspected source, `webui.go` embeds an HTML dashboard and serves it from a loopback HTTP server; a user opens the local dashboard in a browser. The browser-backed Windows opener and its bridge are platform-specific. Release notes for earlier Mac versions describe the existing app-side opener and dashboard; always confirm the current non-Windows behavior from `main_other.go`, `webui.go`, `webui.html`, and the platform build files rather than inferring parity from the Windows UI.

The HTML dashboard uses a JSON state snapshot and posts user actions to a local API. It supports themes, tabs, collection display, settings, backups, history, and other features according to the current source. The local server binds to loopback and checks the `Host` header against expected localhost names to reduce DNS-rebinding exposure. Keep that boundary intact; do not expose the dashboard listener to a network interface.

### A practical platform matrix

| Area | Windows | macOS / other non-Windows |
|---|---|---|
| Main user surface | Native dashboard plus embedded real website view | App-side dashboard served locally and opened in a browser |
| Website opener integration | WebView2 and page-injected JavaScript | Not the same embedded-page path; inspect current release support |
| Local browser session bridge | Windows-only implementation | Platform stub or not applicable |
| Dashboard implementation | Native software-rendered window | Embedded HTML and JavaScript served locally |
| Packaging | Executable, installer, portable/ZIP assets as configured by workflow | App bundles and ZIP/raw architecture-specific assets as configured |
| Live site verification | Manual | Manual; do not infer from compilation |

This table is a guide to architecture, not a guarantee that every listed package is published for every tag. The workflow and release asset list for the actual tag are authoritative.

---

## 3. the codebase at a glance

The main application is a Go package named `main` under `src`. The repository also contains documentation, release workflows, assets, a small installer module, and a Windows signing helper. The exact file list changes over time. Use the repository tree rather than treating this summary as a complete inventory.

### Files that explain the main behavior

- `src/scene.go` defines the current `appVersion`, tab names, and the portable scene builder for the native dashboard. The inspected snapshot sets `appVersion` to `97`.
- `src/core.go` contains shared configuration and app state, HTTP request handling, response classification, token helpers, and the historical native open loop. It is still important for state, monitoring, and non-Windows behavior even where Windows opening uses the website script.
- `src/hub.go` coordinates the primary app state, workers and monitoring, snapshots, pull bookkeeping, hunt assignment, alerts, and update state. Read the actual call sites before concluding a worker is doing live Windows openings; `StartMonitoring` explicitly avoids launching the retired native loop in website-opener mode.
- `src/CapsuleOpener_MENU.js` is the JavaScript UI/opener loaded into the signed-in website page. It reads the current page token for each request, loads capsule names, handles start/stop, and reports pulls/status to the app bridge.
- `src/browser_bridge_windows.go` implements the authenticated loopback bridge and routes supported Triangulet requests through the WebView page when available.
- `src/browser_windows.go` and related Windows files start and manage the WebView2 process and website integration. Keep Windows-specific code behind Windows-specific filenames/build constraints.
- `src/main_windows.go` establishes the Windows tray process, app mutex, dashboard, background monitoring, and lifecycle. It intentionally does not start the retired native API opener in the current website-opener design.
- `src/webui.go` and `src/webui.html` implement the non-Windows local web dashboard and its API/state interaction.
- `src/theme.go` defines the five built-in palettes and theme normalization. `src/customtheme.go` validates and derives custom palette values.
- `src/update.go`, `src/update_plat_windows.go`, `src/update_plat_other.go`, and update-apply files handle release discovery, asset selection, validation, and platform-specific handoff.
- `src/secret.go`, `src/secret_windows.go`, `src/secret_other.go`, and `src/backup.go` cover local secret handling and encrypted backup data.
- `src/downtime.go`, `src/history.go`, `src/odds.go`, `src/hunt.go`, `src/least.go`, `src/eta.go`, and pull-log files implement supporting calculations and persistence.
- `src/discord*.go`, `src/webhook.go`, and `src/ntfy.go` support optional presence and alerts.
- `src/installer/` is the separate Windows setup program. `src/tools/` contains build-time helpers such as icon/version-resource generation.
- `docs/release-notes-vNN.md` records changes for releases where a per-version document exists. The GitHub Release body is also a source of historical details.

### Source-reading order

For an unfamiliar change, start from the user action and trace the code in both directions. For example, for Start, locate the UI action, the Go action handler, the bridge command, the page-side state setter, and the subsequent heartbeat that confirms the change. For an update, trace release parsing, platform asset matching, download validation, and the platform handoff. For a setting, trace the UI field, config update, persistence, synchronization into the live page if needed, and test coverage.

The source map is not a dependency graph. Search for concrete callers and tests. Functions with similar names may serve the retired engine, active website engine, or a platform-specific implementation. Keep that distinction explicit in code comments and docs.

---

## 4. a pull's lifecycle

This section describes the broad intended path of a successful opening in the Windows website-opener architecture. Endpoint names and response schemas are visible in source, but the live service may change; verify against current authorized behavior before making assumptions.

1. The user signs in to the real website in the embedded WebView and completes any verification the site presents.
2. The website establishes its own session. The page makes the current `tokenraw` value available through the site's cookie or page variable.
3. The app detects that the website session is ready. It injects or initializes the opener integration in the page.
4. The page-side opener requests the capsule list through the same site origin, using the current page token and browser credentials. The app dashboard can request a capsule selection while initialization is still in progress; the page retains that selection until its options are ready.
5. A Start command may come from the page's own button or the native dashboard. The page state machine requires a selected capsule. If the dashboard has no saved capsule, current code can choose an available first capsule in the page. That is a usability fallback, not a guarantee that a capsule is available to the account.
6. The page calls the normal open endpoint with the selected capsule. The request awaits the site's response, so the browser event loop yields during network work.
7. A valid response contains result fields such as rarity and trian. The page increments its visible counts and sends a compact pull event to the native app. The app updates its session counters, history, odds, wishlist alert logic, and any relevant rare-pull notifications.
8. The page reports current running state periodically. Go updates the dashboard from that status, rather than treating a queued command as proof of running.
9. If the request indicates an explicit session failure, the page begins the site's normal renewal flow. If it is a browser challenge, the program must not mislabel it as a credential failure or try to bypass the challenge.

### Success, failure, and accounting

The successful pull is a service response, not an optimistic local counter increment. The app should only count valid results. A failed or ambiguous response should not create a fake pull event. A bridge-report failure should be visible in diagnostics but should not erase a successful site result from the page's own display.

A pull event includes capsule, rarity, trian name, and whether it is new. It is not an authentication credential. Credentials, raw tokens, bridge keys, and private webhook values must not be added to pull events or general diagnostic logs.

### Request pacing

The page has a configurable delay. The actual interval includes the site's response time and browser scheduling. A minimum or near-zero delay does not make the site respond faster and does not bypass any server-side limit. On the older native loop, independent lanes use delay spacing and backoff logic; that code's behavior must not be described as the current Windows page loop unless the active call path proves it.

The opener loop must not become a synchronous, unbounded CPU spin. Each loop iteration must yield on a real network await or a timer. This is a key invariant because an event-loop starvation bug can freeze the page, block the UI, and disrupt heartbeats. Tests should exercise the loop under a stubbed environment, and maintainers should still inspect the real script after edits.

---

## 5. windows website integration and local bridge

The bridge is the seam between a native Go process and a website page. It exists because the app needs a responsive native dashboard while authentication and browser trust belong to the actual website view.

### Connection setup

The Windows bridge binds to `127.0.0.1` on an operating-system-selected port. At creation it generates a cryptographically random per-launch key. The server exposes narrowly defined routes for polling jobs, submitting requests/results, reporting session and opener status, and reporting pulls. Requests are authenticated with the bridge key. The listener is not a general-purpose remote API and must not be bound to `0.0.0.0` or otherwise exposed to the LAN.

The bridge tracks readiness and session state separately. A WebView poll shows that the browser transport is alive; it does not by itself prove the user is signed in. The session endpoint reports that separately. Status heartbeats also age out. A stale browser must not leave the dashboard claiming the opener is active forever.

### Browser-mediated requests

The app's browser-aware transport only routes requests to the Triangulet host through the browser bridge when the bridge and session are ready. Other hosts continue through the ordinary native transport. The bridge serializes a job, the page performs the fetch using its own browser context, and the result is returned to the native caller. Request bodies are bounded and encoded for transport. The bridge rejects unauthorized messages and validates response status values before rebuilding an HTTP response.

This design is session reuse through the user-controlled website browser; it is not a Cloudflare bypass. The browser can still be challenged or denied. The app should report the real result and stop or pause when required.

### Supported commands

The bridge has explicit command paths for capsule selection, delay updates, running-state requests, and restricted navigation. Navigation is limited to the Triangulet HTTPS origin. A generic arbitrary-URL command would widen the security boundary and should not be introduced casually.

Start/Stop requires special handling. A response that means “queued” is not equivalent to “started.” The bridge records a timestamp and waits for a newer heartbeat with the requested state. This prevents a stale prior status from acknowledging a fresh command. Start can remain pending while the page is loading its capsule list or controls. Stop should be idempotent and abort an in-flight browser request where possible.

### Credentials delivery

The bridge exposes saved credentials only to the exact expected website origin and validates a per-page nonce in the WebView callback path. The endpoint must remain local, authenticated, origin-restricted, and no-store. Never log the username/password pair. Never send credentials to a user-provided origin, arbitrary URL, or chat. Any adjustment to credential delivery deserves a security review and a focused regression test.

### Bridge maintenance checklist

- Bind only to loopback.
- Keep the random key unpredictable and private; never include it in logs or support reports.
- Preserve request-size limits, timeouts, origin checks, and exact-host checks.
- Separate browser process readiness from signed-in session readiness.
- Expire stale heartbeats and avoid stale status acknowledgements.
- Validate commands and restrict navigation to the first-party HTTPS origin.
- Keep bridge behavior covered by tests, including malformed payloads, wrong keys, and command races.
- Do not assume a CI unit test proves WebView2 callback behavior on a real Windows desktop.

---

## 6. the native application engine and Hub

`App` is the core state holder. Its configuration includes the selected capsule, delay, worker settings, credentials/token where applicable, update options, themes, notification options, and other preferences. A mutex protects mutable state shared by UI and background work. The core file also contains the older native HTTP opener and its supporting error and retry behavior.

`Hub` coordinates the primary app, background monitoring, configured workers in the older worker model, dashboard snapshots, and shared features. It has a supervisor loop, synchronization, pull hooks, counters, samples, history/odds persistence, alert checks, and update state. A `Snapshot` gathers UI-facing state so the renderer does not directly reach into every concurrent subsystem.

### Monitoring is not the same as opening

Current Windows startup calls `StartMonitoring`, whose comment explicitly says it keeps inventory, odds, history, and dashboard data current without starting the retired native opening loop. Windows opening lives in the website WebView. This distinction prevents a second app-side opener from competing with the page script. When modifying startup, keep one authoritative opener path on Windows.

The older native engine remains relevant to non-Windows builds, tests, historical behavior, and shared code. In that engine, an `App` loop can run multiple in-flight lanes; errors are classified; authentication can trigger login behavior where supported; rate-limit handling yields; ordinary failures back off; out-of-coins stops a worker; and a shared coin pool coordinates accounting. Do not copy those semantics into the browser opener without deliberate design and tests.

### Synchronization and workers

The Hub copies configuration and selected data under locks, calculates assignments, and syncs those values to worker instances. Extra workers keep their settings in memory and use separate clients in the native design. The configured worker count and in-flight count determine potential native lanes; those controls do not imply that the website page has created independent accounts or that the service will accept more requests.

Synchronization should avoid holding a broad mutex over network I/O or callbacks. When adding goroutines, ensure shutdown waits for them and that state updates are synchronized. `Hub.Close` stops workers, waits for loops and background work, then flushes history and odds. A goroutine that outlives shutdown can race with temporary test directories, lost updates, or process exit.

### Pull hook and shared data

The pull hook increments session totals and rarity counts, updates per-capsule sample data, stores history and odds, appends pull-log records, and schedules notifications where configured. Mystical goals may stop the active opener. Rare events can update the tray icon or send an optional alert. A new trian may lead to inventory refresh so Least/Wish choices use current collection data.

The hook is shared across opener sources. Keep it idempotent enough for the event path and avoid performing slow work synchronously where it would block the opener. A background callback should use copied values, not mutable maps that another goroutine may change.

### Concurrency and locking notes

There are multiple state owners and multiple mutexes. Before adding a lock, identify the lock ordering and whether callbacks can re-enter Hub or App methods. Avoid calling methods that take the same mutex while holding it. Copy slices/maps under lock before iterating outside it. Use bounded queues or a synchronous fallback when dropping accounting events would be unacceptable. Tests should exercise race-prone transitions where practical (`go test -race` on supported configurations is useful, but not a replacement for careful review).

---

## 7. dashboard, state snapshots, and rendering

### Native dashboard

The native Windows UI is a custom software renderer rather than a conventional widget toolkit. `scene.go` constructs a scene and a `Frame` containing text commands, hit regions, edit rectangles, and scroll limits. Painting code draws colors, rectangles, icons, and text; Windows-specific code handles the native window, input, edit controls, tray, and timer. UI animation state is advanced only while the window is visible so the minimized/tray app can idle instead of repainting continuously.

A `Snapshot` is assembled from Hub and App data. The scene reads that snapshot and builds the visible interface. The UI should not invent business state: Start status, inventory, counts, and update state come from the model. A visual label can be transiently stale until the next snapshot; use the authoritative heartbeat and model state to resolve that.

The scene includes a left-side account/mode/speed/start area and right-side metric tiles and tabs. Tabs in this snapshot include Trians, Stats, Hunt, Log, History, Auction, Luck, and Wishlist. Settings can replace the content area. UI geometry and text are manually drawn, so changes should be checked for hitbox overlap, clipping, focus, keyboard behavior, and scaling.

### Hit testing and scroll regions

The renderer builds explicit hit targets. Overlapping regions require intentional ordering; the topmost registered hit target can win. Scroll containers and row hitboxes must be registered in a predictable order. When adding a row, also check wheel routing, pointer ownership, content clipping, and whether the active scroll offset survives redraws.

### Redraw discipline

An earlier release series fixed flicker caused by forcing a full-window repaint while the opener was active. Redraw for actual state transitions or data changes rather than an arbitrary perpetual animation. Animations should be local and bounded. Avoid rebuilding large DOM or native drawing structures on every pull if data can be coalesced; keep visible counts correct while limiting needless work.

### HTML dashboard

The HTML dashboard has CSS variables for themes, a JSON snapshot poll, event handlers that post actions to a loopback API, and view-specific render functions. It polls while visible and re-renders from server state. Dynamic text should be escaped before insertion into HTML. For user-controlled values, prefer text properties or an escaping helper over string concatenation into markup. Keep API actions narrow, validate them server-side, and include appropriate request headers and host checks.

The browser dashboard and native dashboard are two presentations of the application model. They may not have identical controls on every platform. Keep documentation precise rather than claiming feature parity when the implementation diverges.

---

## 8. collection, modes, odds, history, and estimates

The dashboard turns raw site state and accumulated successful pulls into useful summaries. These are estimates and observations, not promises about future results.

### Collection and inventory

Inventory is loaded from the signed-in service flow and represented as items with name, rarity, capsule, and quantity. The collection view compares owned items with the built-in trian catalog, shows a completion count, and can display owned or missing entries. A successful new pull can trigger an inventory refresh, since a local pull event and a full account inventory are different data sources.

Keep normalization consistent when matching names. Case and whitespace differences can otherwise create duplicate wishlist entries or a false “missing” item. Tests should include unknown items, empty inventories, zero quantities, and case-insensitive matches.

### Fixed and Next modes

Fixed mode directs openings to the selected capsule. Next mode historically advances to another capsule after a Mystical, respecting configuration such as disabled advance. The current UI may label the mode “Next” or “Next on Mystical”; check the current mode normalizer and implementation before changing its stored representation. Persisted configuration can outlive a release, so normalization and migration behavior matters.

### Hunt mode

Hunt ranks capsules using advertised odds and, when enabled, measured results from the player's own pull history. It can spread workers across a chosen number of top-ranked capsules, and optionally favor missing Mystical trians. Measured odds are samples: a small sample can be noisy and must not be presented as a guarantee or as a replacement for the site's stated odds.

A per-capsule record tracks pulls and Mystical results. The aggregate “packs per Mystical” calculation is descriptive. It does not mean the next pull is due, and it should not be used to imply certainty.

### Least and Wish

Least targets a trian the user owns the fewest of, treating a missing item as zero and resolving ties through the mode's selection logic. Wish restricts selection to trians on the user's wishlist, then prefers the least-owned among those. Wishlist alerts can fire when a wished-for trian drops. If a wishlist is empty, the app should explain what is needed rather than silently choose an unrelated target.

Selection logic depends on inventory freshness and on a valid capsule mapping. If inventory has not loaded, the UI should say so. If a configured target is not in the currently available capsule list, the page can fall back to a real available option while making the fallback understandable.

### Stats and history

Session statistics include successful opens, rarity totals, rate samples, and time since a rare result. Persistent history aggregates pulls and coin observations into time buckets. History graphs have time windows; sampling resolution and missing data affect the visual result. Do not compare samples with different durations as though they were equivalent.

The log view is intentionally filtered to high-rarity results in current UI descriptions. The full pull log and dashboard “recent log” may have different retention or filtering. Check the source before assuming the visible log contains every successful pull.

### Luck and ETA

Luck compares observed rarity counts with published odds. ETA estimates the number of openings/time to a collection milestone based on odds, missing items, cost, and measured throughput. Probabilistic expected values are not predictions for one person's exact outcome. Label assumptions and avoid presenting the estimate as a deadline or guarantee.

### Auctions and coins

The dashboard can include coin totals, packs remaining based on configured cost, and auction listing controls. Account state is refreshed separately from individual opening events. Coin estimates may briefly differ from the live site because of update cadence, pending actions, or external account activity. Never assume a local counter is authoritative when the service says otherwise.

---

## 9. sessions, credentials, and privacy

### Website session ownership

The website owns authentication. The app does not need a manually pasted token for the Windows browser-backed path. The JavaScript opener reads the current token on each request so a refreshed site token can be picked up. This is preferable to keeping a stale token captured at startup. The browser signs in through the real website and the user completes any interactive check.

Some historic releases had manual token, clipboard, bookmarklet, and userscript flows. Those are historical features and not a reason to reintroduce them to the current Windows browser integration. Read current Settings and source before describing what is supported now.

### Password storage

`secret.go` defines a common marker-based sealing interface. The Windows implementation uses the operating-system protection mechanism (DPAPI); the macOS implementation uses Keychain behavior where available. If an old config contains an unprotected secret, current code attempts to protect it when saving. If protection fails, the code's fallback behavior must be described honestly; do not overstate protection. A backup passphrase encryption path is separate from local per-device protection.

The UI can display whether local protection is available. The exact non-Windows implementation should be checked before saying all systems have the same protection. Never put passwords, raw tokens, bridge keys, or full credential payloads into logs, screenshots, release notes, issues, or chat.

### Local configuration and permissions

The application stores configuration under the user config directory using the legacy app name, which on Windows resolves under the user's AppData location. Files commonly include config, stats, history, pull log, odds/hunt state, and diagnostics. File permissions are set restrictively where supported. The `TRIOPENER_DIR` environment variable can override the app data directory and is useful for isolated tests.

Changing a data path can strand existing user settings and credentials. Do not rename the folder without a migration plan. Config decoding should tolerate missing keys and apply defaults; versioned migrations should be narrow and tested.

### Diagnostic data

A support report or debug log should answer operational questions without exposing secrets. Redact credential-like strings and review log lines before sharing. A report should say what happened, the endpoint/status class, and relevant app version/state, not reveal the actual authorization value. Reports are user-controlled and should not be uploaded automatically without clear consent.

---

## 10. cloudflare and responsible failure handling

Cloudflare may return an HTML verification page instead of the expected API response. Historically, an HTTP 403 could be incorrectly called “token rejected.” The code now distinguishes a recognizable challenge by status, headers such as `Cf-Mitigated`, and response text markers. A challenge is not evidence that a password or token is wrong.

The native core uses a shared circuit breaker with a 15-minute cooldown. A challenge pauses app requests across workers, records safe diagnostic details, and avoids retry storms. A user-triggered manual refresh can make a controlled retry after the user completes the website check, with a separate rate limit. A challenge can still recur; browser clearance is not guaranteed to authorize an unrelated native client.

The Windows browser-based opener uses the website's own visible page session and detects challenge-like responses. It must still let the user handle the challenge normally. The app must not solve the challenge, forge clearance, hide automation, impersonate a browser to avoid policy, or keep hammering a blocked endpoint.

A session-expired response is a different case. The page recognizes a small set of explicit session-reset messages and starts a normal logout/login renewal flow. A generic HTTP 400 is not enough to log out. A 401/403 should also be interpreted with challenge detection first, so an intermediary challenge is not mislabeled as bad credentials.

### Failure classification principles

1. Inspect both HTTP status and a bounded response body where needed; some APIs return error messages in a 200 response.
2. Detect a browser challenge before classifying authentication failure.
3. Treat explicit session expiry separately from malformed input or generic server errors.
4. Stop or back off on rate limiting and repeated failures; do not turn errors into rapid loops.
5. Keep user-facing text accurate and actionable without claiming that the app can force access.
6. Avoid logging sensitive request headers, cookies, tokens, or passwords.
7. Preserve a clear route back to user-controlled sign-in and refresh.

---

## 11. settings, themes, data, and backups

### Built-in and custom themes

The current native theme list contains five built-in choices: red, green, blue, dark, and white. The old saved name `light` normalizes to `white` so older configuration remains usable. Unknown names fall back to a safe built-in theme. Custom themes store four user-selected colors and derive supporting shades such as panel, edge, muted text, and track colors. A maximum of twelve custom themes is enforced in the inspected implementation.

Custom theme keys use a normalized name. Registration clears stale custom entries and re-registers the configured list. Theme code shares data between the native renderer and the HTML dashboard through a palette/CSS variable map. Keep normalization, selection, deletion behavior, and render output in sync. Theme changes should not accidentally reset a saved custom theme to dark because a built-in-only validator rejected it.

### Settings categories

Depending on platform and release, Settings includes appearance, updates, diagnostic export, sign-in or account controls, opener speed, startup behavior, auto-open behavior, downtime, keep-awake, phone notifications, Discord options, backups, and credential-protection status. Confirm that a setting exists on the target platform before documenting or testing it.

### Encrypted backups

The backup implementation packages configuration and selected history/log state into one file. It derives a key from a user passphrase with PBKDF2-SHA256 and encrypts/authenticates with AES-256-GCM. The format has a magic/header marker, random salt and nonce, and an authenticated payload. The passphrase has a minimum length. Losing the passphrase means the backup cannot be recovered; advise users to keep it safe, but never ask them to share it.

A backup may move settings between machines, unlike DPAPI/Keychain local protection. That is why the backup encryption is a separate layer. When importing, confirm the replacement behavior to the user and validate malformed, truncated, wrong-passphrase, and unsupported-version files. Do not silently overwrite current data on parse failure.

### Downtime and keep-awake

Downtime settings represent recurring local-time intervals when opening is paused and later resumes. Parsing should reject invalid ranges and handle crossing midnight deliberately. Keep-awake asks the operating system not to suspend the device while opening; it does not require the display to stay on. Both are user preferences and should stop cleanly when the app exits.

---

## 12. notifications and discord integration

The application can notify about rare pulls, wishlist results, low coins, session problems, or periodic summaries. Availability depends on platform and settings. The pull hook is the common source for events, while the actual delivery may be asynchronous.

### Discord Rich Presence

Rich Presence needs the Discord desktop app and local IPC integration. It displays the app activity and a count. It is optional and should fail gracefully if Discord is not running. It should not block opening or dashboard refresh.

### Mystical alerts through a relay

Some versions use a Cloudflare Worker relay for Discord alerts. The webhook URL belongs in the Worker secret named `DISCORD_WEBHOOK_URL`, not in the app source, a public repository, config examples, or release notes. The client should send only the intended alert payload. Since v75 the relay and app filter to Mystical pulls rather than Chroma. If Worker source changes, the server-side Worker must be redeployed; updating a local file alone does not change the hosted Worker.

### ntfy and local alerts

Phone notifications can use ntfy with a user-selected private topic. A topic that acts as a bearer-like secret should not be pasted into a public issue. Sound and tray notifications should be bounded and non-blocking. Notifications supplement the UI; they are not proof that the service accepted any later operation.

---

## 13. updating and installation

The updater reads GitHub release metadata, selects a compatible asset for the current system, checks whether the release is newer (or, for rollback, older), downloads with limits, validates the result, and invokes a platform-specific install/restart handoff.

### Release discovery and version parsing

`update.go` parses version strings numerically rather than comparing them as arbitrary text. It ignores drafts and prereleases for ordinary latest-release checks. The primary repository is `crysticat/Triangulet-Plus`; a legacy repository is retained as a fallback for older installs. The release API is a data source, not a reason to trust arbitrary asset hosts.

The previous-version picker lists published releases with compatible platform installers. In v97 it is exposed as a user-selectable rollback path. A downgrade disables automatic update so the app does not immediately upgrade itself back; the user may re-enable it. Check the current pagination behavior in source before asserting how many pages it reads; release history can exceed one API page.

### Download validation

The updater limits the size, restricts HTTPS downloads to GitHub-owned hosts and acceptable redirects, and uses GitHub's SHA-256 asset digest or a checksum asset when available. It rejects checksum mismatches, incomplete size-only downloads, and files that do not look like a program for the current platform. Do not weaken these checks to make a broken release install “work.” Fix the release asset or metadata instead.

A checksum protects against corruption or a mismatch relative to the release metadata; it is not the same thing as a publisher code signature. The release workflow does not automatically code-sign the executable. Do not imply that a checksum proves the binary was signed by a trusted publisher.

### Windows handoff

Windows updates cannot replace a running executable reliably. The app stages a versioned download and uses a separate installer/helper handoff after the old process exits. The single-instance mutex is part of startup coordination. Historical releases fixed waiting, backup, replacement, and mutex-ownership bugs. Preserve the mutex name and the wait/ownership semantics. On replacement failure, keep the old executable where possible and show a useful error rather than silently claiming success.

### macOS handoff

The Mac path uses platform-specific app-bundle and updater assets. Releases have included Intel and Apple Silicon packages. Check `update_plat_other.go` and the workflow for current matching rules, install instructions, and architecture naming. A successful Go cross-compile does not by itself prove an app bundle is correctly signed, notarized, launchable, or accepted by Gatekeeper.

---

## 14. tests, verification, and manual QA

Tests protect narrow invariants and make regressions reproducible. They do not replace end-to-end testing against the live website.

### Useful test families

- Core and Hub tests: request classification, worker coordination, counters, stop behavior, monitoring, and state updates.
- Login and Cloudflare tests: explicit session-expiry recognition, challenge classification, cooldown behavior, and truthful error messages.
- Browser bridge tests: authorization, malformed requests, status/session transitions, command confirmation, and pull reporting.
- Website opener tests: page initialization, pending capsule/running commands, session-resume marker, request timing/yielding, and relevant DOM behavior.
- Update tests: version parsing, compatible asset selection, pagination, host restrictions, checksum handling, executable checks, downgrade/auto-update behavior, and release asset names.
- Theme tests: built-in choices, legacy mapping, custom color parsing, naming, limit, registration, and deletion fallback.
- Backup tests: encryption round trip, wrong passphrase, malformed data, and minimum passphrase length.
- Web UI tests: localhost-only host validation, API behavior, embedded data, and page syntax/features.

The exact filenames change; use the current `*_test.go` files in `src` as the definitive list.

### Local checks

From the Go module directory (currently `src`), run formatting and tests before packaging. The project also uses JavaScript syntax or behavior checks for page code and may need Node installed. Python tooling and image packages are needed for icon/resource generation where the workflow calls them. Build each target using the same versions and commands as CI when possible.

Suggested review sequence:

1. Read the diff and identify affected platforms and active code paths.
2. Run `gofmt` on changed Go files.
3. Run Go unit tests in `src`.
4. Run Node-based opener tests and syntax checks if JavaScript changed.
5. Run platform compilation/package checks, including Windows and both Mac architectures as configured.
6. Inspect generated filenames and release notes against updater matching rules.
7. Manually exercise the actual UI and website flow on a real supported machine if the change touches WebView, login, tray, or installer behavior.
8. State exactly what passed and what was not testable.

### Manual Windows verification checklist

- Launch normally; verify the dashboard and tray icon appear.
- Confirm the website view is launched without unexpectedly stealing foreground focus.
- Sign in through the real site and complete any challenge manually.
- Confirm the opener UI appears after the page session becomes ready.
- Start from the website and from the native dashboard; ensure the dashboard reflects a fresh heartbeat.
- Stop during an in-flight request; confirm later loop iterations stop and the state is not stuck.
- Test session renewal with a safe test account and verify a previously running opener resumes only when appropriate.
- Confirm an explicit Stop clears the resume intent.
- Hide/show windows, minimize/restore, and verify labels repaint correctly.
- Test updater handoff on a disposable install; confirm settings survive and old binaries are not lost on failure.
- Test challenge handling without attempting to bypass it; ensure retries pause and wording is accurate.

### Manual Mac verification checklist

- Install the app using the published instructions for the target architecture.
- Confirm the local dashboard is served only to the local machine and works in the supported browser.
- Exercise settings, tabs, backup import/export, update checks, and shutdown.
- Verify architecture-specific updater asset matching and app bundle launch.
- Confirm any saved-secret protection wording matches the platform implementation.
- Record any platform-specific feature gaps; do not assume the Windows WebView design is present.

### What CI cannot establish

CI cannot complete a real Cloudflare challenge, sign in to a user's account, validate the site's current responses, guarantee that the server permits a request, or fully exercise the Windows tray/WebView user experience. Automated tests should use fakes and local fixtures, never real credentials. Report live-site verification as separate manual evidence.

---

## 15. release-by-release history, v34 through v97

This is a digest of the published release notes and repository documentation available for the project. It groups related releases so the evolution is understandable. It is not a verbatim copy of each release body. Where an old note is brief or informal, this guide does not invent missing implementation details. Read the tag's original GitHub release for exact download assets and wording.

### v34–v42: the original opener takes shape

The early product was called Triangulet Opener. The first notes focus on extracting downloaded archives and launching the executable; v36 explicitly warned that the Windows executable was unsigned and that Windows would show a warning. These are installation notes rather than detailed engineering changelogs.

By v37 the product had Settings, theme choices, update controls, phone alerts through ntfy, encrypted export/import backup, and password protection using Windows encryption or Mac Keychain. The release also introduced a “what's new” view after an update. This established a recurring product principle: settings and history are valuable user data, so updates and backups must preserve them.

Version 38 made automatic updates opt-out and added keep-awake support. It also addressed image loading while scrolling quickly and wrote updater failures to a local log. The note explained that antivirus could flag an unsigned application; it did not authorize evading antivirus. The correct maintenance response is legitimate signing, transparent provenance, and accurate diagnostics.

Version 39 changed the request/recording pipeline so UI bookkeeping would not hold up the next pull and delay spacing would be per lane rather than synchronized into bursts. It added hourly summaries with opened counts, rare results, and coin changes. The implementation lesson is to decouple slower accounting from the request lane without losing events or creating unbounded queues.

Version 40 added luck and first-collection estimates, hunt ranking that could blend site odds with personal observations, daily downtime windows, and an auction selection fix. The feature set shifted from merely opening capsules toward collection planning and observability. All estimates remain probabilistic and depend on assumptions and samples.

Version 41 added Least and Wish targeting and a Wishlist tab, plus a Mac dashboard fix. Version 42 gave each native worker its own connection to the service, allowing independent connections in that older architecture. That does not imply the server permits unlimited concurrency; actual performance and limits remain external.

### v43–v47: new name, themes, and token-related experiments

Version 43 renamed the project Triangulet Plus, introduced custom themes, credited the maintainer, fixed Least/Wish configuration normalization, and improved login-field handling/error reporting. The naming transition retained compatibility concerns for old installs.

Version 44 responded to a site-side Cloudflare check that blocked programmatic login. It improved the message, stopped repeated attempts, provided a user-directed paste-token option, and switched update discovery to the new repository with an older repository fallback. Version 45 added clipboard pickup and a bookmarklet; v46 added an optional userscript that sent a fresh token to a local app endpoint, with a setting to disable pickup. These are historical approaches and should not be mistaken for the current Windows embedded-session architecture.

Version 47 corrected the misleading interpretation of any HTTP 403 as a rejected token. It distinguished a Cloudflare browser challenge from token failure and stopped retrying. This distinction is foundational: failure classification must inspect challenge evidence before auth status.

### v48–v52: browser visibility, diagnostics, circuit breaker

Version 48 added a visible WebView2 browser window for manual site sign-in, while explicitly noting that the opener's API requests were not yet routed through that browser. Version 49 added a debug-log export and safe diagnostics around token attempts without logging raw secrets.

Versions 50 and 51 introduced and expanded challenge detection plus a shared 15-minute circuit breaker. Capsule and inventory work was paused after a challenge, preventing repeated blocked requests and log noise. The release notes repeatedly stated that the app did not bypass Cloudflare and that browser verification did not guarantee authorization for a separate native HTTP client.

Version 52 made a controlled user-triggered refresh possible during the cooldown, rate-limited manual retries, cleared stale warnings after success, and added a redacted support report. This demonstrates a good recovery design: stop automatic retries, give the user a bounded explicit retry path, and gather useful but redacted diagnostics.

### v53–v60: browser-backed session and opener transition

Version 53 routed Triangulet requests through same-origin browser `fetch` when the visible Windows browser was connected, using a loopback-only bridge and per-launch key. The user remained responsible for login and verification. Version 54 formalized browser-session sign-in and defined behavior for explicit HTTP 400 session-reset wording, while leaving unrelated HTTP 400 errors alone.

Version 55 integrated the original Bmincs `CapsuleOpener_MENU.js` into the signed-in page on Windows and made the real website the opener host. The old native opener stopped starting automatically in the background. Version 56 added Mac packaging while keeping the older native dashboard/app-side design on Mac; the note was explicit that the embedded browser opener was Windows-only.

Versions 57 and 58 removed the competing native opening path for Windows, read the current website token for each request, handled explicit session reset responses, and fixed opener visibility after sign-in. Version 59 restored a broad Windows dashboard: trians, stats, hunt, log, history, auction, luck/ETA, and wishlist. It synchronized website pulls into local metrics and synchronized target modes into the page opener. Version 60 added protected saved-login fields to the Windows dashboard and optional automatic open after sign-in. Cloudflare checks remained user controlled.

### v61–v75: packaging, startup reliability, session renewal, user experience

Version 61 focused on Windows self-update through a helper and Mac updater binaries for Intel and Apple Silicon, with tests for release asset naming. Versions 62 and 64/65 continued release work; the available repository list has no v63 release entry in the history considered here. Version 64/65 added or refined session refresh, opener resume, editable delay, Start behavior when no target was configured, scrolling, and cleaner Discord presence. The v65 note described renewal after roughly 59 minutes 30 seconds; later notes refined this timing and path.

Version 66 fixed WebView reveal timing and prevented repeated startup retries/dialogs. Version 67 filtered the log to Chroma, Mystical, and Unique pulls. Version 68 corrected update repository selection. Versions 69 and 70 corrected embedded app version reporting and release version consistency.

Version 71 fixed Start and Open website readiness, added scheduled website session renewal, and improved the Windows title bar. Version 72 reworked Start queuing and session testing. Version 73 improved queued Start, capsule fallback, staged update checksum verification, helper timing, visible updater errors, and preservation of the old executable after failed replacement. Version 74 fixed mutex ownership during update relaunch. Version 75 made Discord rare-pull alerts Mystical-only and documented redeployment of the relay Worker.

### v76–v82: visual choices, login persistence, and diagnostics

Version 76 added a large theme gallery and a Nunito visual refresh. Version 77 persisted the session-renewal deadline across page navigation, used token expiry when available with a fallback, and initiated renewal after explicit unauthorized/session-expired responses while keeping Cloudflare challenges manual. Version 78 removed the large gallery and settled on five built-in themes: red, green, blue, dark, and white, mapping old light configurations to white.

Version 79 added performance-measurement guidance focused on observing normal requests, timing, counts, and successful throughput. It explicitly discouraged sharing secrets, replaying or modifying requests, or bypassing rate limits. Version 80 broadened login-form detection and retained protected local credential storage. Version 81 added a one-second wait for the real login form to render. Version 82 made the login flow interact explicitly with the visible form, dispatching input/change events and submitting the normal button, while keeping session-resume behavior and adding regression checks.

### v83–v90: reliable website window, credential form handling, renewal recovery

Version 83 fixed website window reveal/retry behavior, navigated to the actual login route for renewal, and changed the native interface font to Titan One while retaining themes and updater behavior. Version 84 prevented repeated foreground activation during readiness waits and re-found the password field after username entry could re-render the form. Version 85 further prevented background readiness checks from stealing focus and improved password input completion. Version 86 fixed Windows update installation to launch the versioned Setup installer, added clearer handoff errors, and added periodic opener heartbeats with stale-status expiry.

Version 87 preserved running status through renewal and fixed redraw after restoring the dashboard. Version 88 addressed a login-navigation race that could send a false stopped status before the bridge remembered the running opener. Version 89 corrected credential autofill nonce timing and added a regression test. Version 90 returned to `/stats` after successful sign-in, retained the renewal handoff, and retried Start until a live heartbeat appeared. These releases show that session navigation, status reporting, and opener intent are separate state machines that must be coordinated.

### v91–v97: authoritative Start/Stop, smoother UI, and rollback

Version 91 stopped acknowledging dashboard Start before the website opener actually ran, queued commands until capsule/control readiness, and fixed blank labels after window resize/minimize/restore. Version 92 routed Start/Stop through the actual website opener handlers, made Stop idempotent, and stopped repainting the full dashboard continuously just because opening was active.

Version 93 strengthened the state transition: commands wait for a fresh heartbeat confirming the requested state; queued stale reports are dropped when a newer command arrives; Stop aborts an in-flight browser request where possible; and the UI redraws on real state/data changes. CI covered syntax, bridge/opener tests, and executable/installer builds, while live click-through, updater execution, and automatic signing remained separate verification tasks.

Version 94 introduced deliberate one-second pacing through the automatic renewal navigation and form steps, then resumed after the `/stats` page settled. Version 95 fixed renewal resume ordering so Start was requested before dashboard inventory/capsule refresh, with a fallback capsule if none was configured. Version 96 persisted running intent in same-origin `sessionStorage` during heartbeat and cleared it on explicit Stop, with regression coverage. Version 97 retained that fix and added a previous-version picker for compatible published releases. Downgrade uses existing checksum/executable/handoff checks and disables automatic upgrades until re-enabled. The release note states that Cloudflare verification is manual and automatic code signing is not configured.

### Historical change themes

Across the release sequence, the project repeatedly learned the same engineering lessons:

- The website is the source of authentication and opening truth.
- Browser readiness and sign-in readiness are different states.
- A command being queued is not the same as the requested state being reached.
- Session renewal must preserve intent through document navigation but honor an explicit Stop.
- A challenge is not a bad password and should not trigger a retry storm.
- Updater names, digests, process handoff, and mutex ownership are part of correctness, not packaging polish.
- Dashboard performance matters during long-running sessions; bound logs, avoid needless redraws, and keep expensive bookkeeping out of the hot path.
- Cross-platform packaging must not imply identical platform features.

---

## 16. building and publishing a release

The repository snapshot includes release workflows under `.github/workflows/`; inspect the active workflow before using commands below. Workflow filenames and current triggers can change. A commit that changes the application version can trigger publishing depending on the workflow, so use a branch and pull request unless a release is intended.

### Before changing a version

1. Check the default branch and current tag/release. Do not infer the next version from memory.
2. Read the active release workflow and current README build instructions.
3. Find `appVersion` in `src/scene.go`; use the version expected by the workflow.
4. Read the latest release notes and inspect the relevant code/tests.
5. Run the existing test suite before making changes.
6. Make a focused change and add regression coverage for the failure mode.
7. Add `docs/release-notes-vNN.md` if the workflow requires a versioned notes file.
8. Review output asset names against the updater matchers and workflow upload list.

### Packaging principles

Release assets historically include a Windows Setup installer, a portable Windows executable, a compatibility-named executable, Windows ZIP, Mac ZIP, and raw Mac architecture-specific updater binaries. Exact names are part of the interface between release workflow and installed updaters. The workflow, not this historical list, is authoritative for the next release.

Do not commit generated executables or app bundles unless the repository explicitly requires them. Build scripts may clean output directories, so rebuild all artifacts before packaging. Verify checksums/digests and ensure release notes correspond to what was built. Version strings embedded in the binary, installer, app bundle, and release tag must agree.

### Signing

A signing helper exists for a user-provided Windows code-signing certificate and Windows SDK `signtool`. The repository notes say automatic signing is not configured in the release workflow. Never ask for a private certificate or signing password in a public issue or chat. Signing credentials belong in a secure local or CI secret store with narrowly scoped access. Do not claim an unsigned artifact is signed.

### Release notes style

Keep notes concise, factual, and organized by fix/addition/testing/limitations. Mention which platform builds and tests ran. State manual verification limits plainly. Preserve user-facing caveats such as manual Cloudflare verification and the absence of automatic code signing. Do not overstate performance or security guarantees.

---

## 17. maintenance checklist and troubleshooting

### Before merging code

- Does the change affect Windows, non-Windows, or both?
- Is the modified code on the active path, the legacy native path, or a test-only path?
- Does it alter a persistent config field, file name, mutex, release asset name, endpoint, or browser bridge message?
- Is the state protected across goroutines and page navigation?
- Does a Stop remain authoritative across pending commands and renewal?
- Does error classification preserve the Cloudflare/auth/session-expiry distinction?
- Are secrets absent from diagnostics and test fixtures?
- Is there a regression test that fails before the fix and passes after it?
- Do docs accurately describe what CI and manual testing established?

### Common symptom: Start does nothing

Check in sequence: Is the website process alive? Is its page loaded on the expected site? Is a signed-in session reported separately from browser readiness? Did the capsule list load? Was the selected capsule accepted? Did the dashboard command arrive? Did the page report a fresh running heartbeat after the request? Look at the current status and bounded logs. Do not mark the UI as running just because the command endpoint returned success or “queued.”

### Common symptom: dashboard says running after the page stopped

Check heartbeat freshness and status queue ordering. Ensure a stale queued status is discarded if a newer Start/Stop changes state. Verify the app expires stale state and that page navigation does not leave a phantom running value. Explicit Stop should clear both app and page resume intent.

### Common symptom: opening pauses or asks for sign-in

Distinguish a normal session expiration from a Cloudflare challenge, a network error, an out-of-coins response, and an ordinary server error. Use the real website flow for sign-in and any verification. Do not paste credentials into diagnostics. If a challenge is active, wait or use the supported manual refresh flow; do not increase retries.

### Common symptom: update is offered repeatedly or installation fails

Confirm the installed embedded version, release tag, asset names, architecture, digest metadata, downloaded size, and executable format. On Windows check the helper log and single-instance mutex handoff; ensure the previous app has exited and the old binary is preserved if replacement fails. On Mac check the app-bundle structure, architecture, permissions, and install instructions. A failed install should not be reported as a successful update.

### Common symptom: UI flicker or blank text

Inspect repaint scheduling, minimize/restore handling, cached surfaces, and whether animation advances while hidden. Repaint on state changes; avoid a continuous full-window loop. Verify the actual native window in addition to the pure scene tests.

### Common symptom: themes fall back to dark

Check normalization, the set of built-ins, custom theme registration order, config decode, key normalization, and deletion behavior. Old `light` should map to white. A custom theme key must be validated against registered custom themes as well as built-in names. Test both persisted and freshly selected values.

### How to report verification

A good handoff lists changed files, behavior, tests run, target platforms built, manual checks performed, and any known gaps. Distinguish “compiled” from “installed” and “unit-tested” from “verified on the live website.” Never say a release was uploaded unless the GitHub operation actually succeeded and the release page confirms it.

---

## 18. glossary and subsystem index

**App** — The main Go state holder for configuration, counters, current run state, token metadata, client, and related data.

**Asset matcher** — Platform-specific logic that chooses the correct release file by name and target OS/architecture.

**Backup** — A passphrase-encrypted portable file containing selected settings and data; separate from local OS secret protection.

**Bridge key** — A random per-process secret required by local browser bridge endpoints. It must never be logged or exposed.

**Browser challenge** — A verification response from Cloudflare or another intermediary, distinct from an invalid credential response.

**Capsule** — A game container selected for opening.

**Circuit breaker** — A shared cooldown that pauses repeated work after a challenge to avoid hammering blocked endpoints.

**Collection** — The account's owned trians compared with the built-in catalog.

**Dashboard** — Native or browser-based UI showing app state and controls.

**DPAPI** — Windows Data Protection API used by the platform implementation to protect some local secrets.

**ETA** — An estimated amount of work/time based on current assumptions and observed rate; not a guarantee.

**Heartbeat** — A periodic page-to-app report of current website opener status. Freshness matters.

**Hub** — Coordinator for the primary app, worker coordination, monitoring, shared statistics, alerts, and update state.

**In-flight request** — A request sent but not yet completed. Stop should prevent additional loop iterations and abort current work where practical.

**Least mode** — Target selection favoring the trian with the smallest owned quantity.

**Loopback** — A network interface address that refers to the same device, typically `127.0.0.1`.

**Mystical** — A high-rarity result used by several goals, alerts, and hunt calculations.

**Nonce** — A per-page value used in the credential bridge checks to bind a request to the intended WebView page.

**Odds sample** — Counts accumulated from observed pulls; useful for summaries, but potentially noisy and not predictive of a guaranteed next result.

**Open/pull** — A successful capsule operation returning a trian.

**Opener script** — `src/CapsuleOpener_MENU.js`, executed in the signed-in Windows website page in the current embedded-browser design.

**Session renewal** — A user/site sign-out and sign-in navigation intended to restore valid website state while preserving opener intent where appropriate.

**Snapshot** — A UI-facing copy of state assembled by the app/Hub for rendering.

**Stop intent** — An explicit user request not to continue. It must clear automatic resume markers so renewal cannot unexpectedly restart after a deliberate stop.

**Trian** — A collectible item returned by the game.

**Wishlist** — User-selected trians used by alerts and Wish targeting.

**Worker** — An older native engine instance in the Hub model. It should not be confused with browser tabs, WebView processes, or service-side accounts.

### Where to look by task

- Opener UI, request path, page timers, session marker: `src/CapsuleOpener_MENU.js`.
- Loopback protocol, auth checks, heartbeats, request routing: `src/browser_bridge_windows.go`.
- WebView startup, navigation, injection, and Windows lifecycle: `src/browser_windows.go`, `src/main_windows.go`, and related Windows files.
- State, API response classification, config, legacy native loop: `src/core.go`.
- Shared counters, sync, notifications, and snapshots: `src/hub.go` plus the focused feature files.
- Scene layout and tab dispatch: `src/scene.go`, `src/views.go`, `src/ui.go`, and panel/window files.
- HTML dashboard: `src/webui.go`, `src/webui.html`.
- Release parsing and download verification: `src/update.go` and platform update files.
- Theme migration and custom palette validation: `src/theme.go`, `src/customtheme.go`.
- Local secret protection and encrypted export: `src/secret*.go`, `src/backup.go`.
- Exact user-facing changes: the GitHub Release body and matching `docs/release-notes-vNN.md` when present.

---

## closing note

The safest mental model is that Triangulet Plus is a local coordinator and dashboard around a user-controlled website session. The site owns authentication, challenge policy, account limits, and the result of each opening. The desktop app owns presentation, local preferences, summaries, update mechanics, and carefully bounded communication with the page. Keep those responsibilities separate, make state transitions observable, preserve explicit user intent, and document uncertainty honestly.
