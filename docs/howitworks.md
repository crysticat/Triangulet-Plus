# continue.md: how triangulet plus works and how to rebuild it

This document is written to be read aloud. There are no pictures and no tables, only plain sentences and short lists. If you read it start to finish you should understand what the product is, why it looks the way it does, how every release from v34 to v98 came about, and how to build the next release from nothing but the GitHub repository. Today is the fifth of December 2026. The latest published release is v97. A v98 exists as local commits that could not be pushed because of a GitHub permission problem, explained near the end.

## 1. what the product is

Triangulet is a browser game at the address tri.pengpowers.xyz, referred to here as legacy triangulet. Players open capsules (packs) and collect trians, which are collectible characters. Every capsule open gives one trian with a rarity: Uncommon, Rare, Epic, Legendary, Chroma or Mystical, rare ones being much less likely. There are 117 trians in total, a coin economy, an auction house, and a login that expires after about one hour.

Triangulet Plus is a fan made desktop app that opens capsules for the player in the background, signs back in when the session runs out, and shows a dashboard of the collection, odds, luck and history. It is unofficial and has nothing to do with the game's owner. The owner of the project is a person who goes by crysticat, real name Adrian Romo, GitHub user crysticat or crysticatt, MIT license. The original capsule opener is a small JavaScript console script that you paste in the browser. The first version of this whole project grew out of that script. It reads the login token from a page variable called triangulet dot tokenraw, calls the site's capsule list endpoint at slash data slash trians, and posts to slash api slash open with a capsule name, with a tiny delay between requests.

The app was first called Triangulet Opener. In version 43 it was renamed Triangulet Plus. An earlier idea of a separate sidebar client also called Triangulet Plus was scrapped by the owner; do not propose it again.

## 2. standing instructions from the owner

These came from the owner over the whole conversation and still apply.

Always keep the progress tracker, the task list widget, up to date. Build for both Windows and Mac. Put the version number in every output file name, for example TrianguletPlus-Setup-v97.exe. With every release, give the release notes in a copy and paste block in the reply. Keep the code in GitHub in folders with the readme visible: source in a folder called src, documents in docs, signing material in signing. Never ask for or accept user tokens or passwords in chat. Never help evade antivirus or bot protection; only legitimate fixes. The owner likes short plain explanations, lowercase text in the readme, and fast iteration; they publish or approve releases themselves.

## 3. the repository

The code lives at github.com/crysticatt/crysticat-triangulet-opener, and the published releases and updater live at github.com/crysticat/Triangulet-Plus. The release list there runs from v34 to v97 with no release for v62's neighbour v63; v62 and v64 and later exist. The updater checks the Triangulet-Plus repository first and falls back to the older repository so old installs are not stranded.

Top level of the repository: LICENSE, README.md, appicon.png, a docs folder, a signing folder and the src folder. The docs folder holds one release notes file per version named release-notes-vNN.md, two Cloudflare worker scripts for Discord alerts (relay v71 and relay v75, and v75 is the current one), a note about the visible browser (v48) and a screenshot called web-trians.png. The signing folder holds instructions and a script for making a self signed certificate; actual code signing is not set up.

Inside src: about 18,000 lines of Go in a single package called main, plus a second tiny module in src/installer for the Windows installer, a Python script src/tools/genres.py that builds the Windows icon and version resource, an assets folder with two fonts (Nunito and Titan One, both under the SIL open font license, the workflow downloads Titan One), and the bundled web script src/CapsuleOpener_MENU.js. The only third party dependency is github.com/moxcomic/go-webview, which gives an embedded Microsoft Edge WebView2 window on Windows. Everything else is the Go standard library. Go version is 1.22.

## 4. how the app is built, in parts

Think of the program as five layers.

First, the engine. A type called App holds one logged in connection: configuration, token, counters. A type called Hub owns a primary App and extra worker Apps, and aims them. Each worker runs a loop, called a lane, that posts to the open endpoint. Modes decide which capsule or trian the workers target: fixed (one capsule), advance or next (move on after a Mystical), hunt (the capsule with the best Mystical odds, blending the site's published odds with odds measured from your own pulls), least (the trian you own the fewest of, ties broken at random but kept), and wish (like least but only among starred trians on a wishlist). There is a downtime feature where the user types hours like three twenty pm to four pm and the opener pauses. Each worker has its own network connection so several workers genuinely parallelize. Settings, history, pull log and secrets are stored in a folder under the user's application data called TrianguletOpener, in config.json and other files. The folder name was never changed from the original so that updates carry over logins and settings.

Second, the Windows interface. It is a hand written software renderer, not a framework: a Canvas and a painter draw rounded rectangles and text into a bitmap, a scene builder lays out tabs (Trians, Stats, Hunt, Log, History, Auction, Luck, Wishlist), and hit ids such as tab colon three or pick colon name decide what a click means. The topmost registered hit wins, so scroll areas must be registered before their rows. Native edit boxes are overlaid for typing. The theme is a set of color globals. Titan One became the UI typeface in v83. The window size is 960 by 556.

Third, the embedded website window. From version 55 the main thing in the Windows app is a WebView2 window showing the real triangulet site. The user signs in there and passes any Cloudflare check by hand, like in any browser. After the page exposes the token, the app injects CapsuleOpener_MENU.js into that page, and that script does the actual opening with the page's own cookies. A loopback only bridge with a random key per launch lets the app talk to the page: it sends commands such as start, stop, select a capsule, set the delay, and reads status heartbeats back. Requests the dashboard needs for inventory, coins, odds and the auction go through the page's own fetch so Cloudflare sees a normal browser. Closing the window hides it to the system tray; the tray menu has Open website and Exit.

Fourth, the updater. It asks the GitHub releases API for the newest release, finds the asset matching the platform (TrianguletPlus-vNN.exe or TrianguletOpener-vNN.exe on Windows, a mac binary per architecture on Mac), checks its sha256 digest, then hands over to the versioned Setup installer which replaces the installed app and relaunches. A single instance mutex handoff makes the new process wait for the old one. Version 97 added a previous version picker and turns automatic updating off when you downgrade.

Fifth, the Mac build, which is the older design: a background app serving a local dashboard in the browser, written as one embedded HTML page with data attributes for themes. It is not the website window design, so on Mac the Cloudflare check can still block it.

Other features: Discord rich presence showing total capsules opened; Discord mystical alerts through a Cloudflare worker that holds the webhook in a secret named DISCORD_WEBHOOK_URL (never in the app); ntfy phone alerts; an encrypted backup export; keep PC awake; an hourly summary; a Luck tab with time to a full collection; a Copy support report button that redacts secrets; Export debug log; and a Test relogin button.

## 5. the story of the versions

Versions 34 to 42 (before the rename) built the native opener with a hub of workers, a login using a saved username and password against the site's login endpoints, a software renderer UI, a Mac dashboard, and many features: hunt mode, auction, settings with themes Dark Light Blue, ntfy alerts, encrypted backup, password protection through DPAPI on Windows and Keychain on Mac, keep awake, hourly summary, smoother request spacing per lane, a Luck tab, downtime hours (the owner asked for paused hours, not active hours), and least mode, wish mode and a wishlist tab in version 41. Version 40 had a Mac dashboard script typo that blanked the page; v41 fixed it, and a test now syntax checks the dashboard script with node.

Version 43 renamed the app to Triangulet Plus, added custom themes (four colors, the rest derived), a made by crysticat credit bottom right, fixed Least and Wish not being selectable (a config check reset them), and made login robust to a wrong first guess. Version 44 detected the Cloudflare Just a moment page on the login and stopped retrying, and added a Paste token button and the Triangulet-Plus update repo. Version 45 watched the clipboard for a token and added a bookmarklet. Version 46 added a Tampermonkey userscript plus a localhost listener on port 8766 accepting tokens only from the site's own origin. Version 47 stopped labelling every 403 as a bad token. It then turned out Cloudflare was blocking all of the native app's requests, not just login, so no token trick could help. I will not build anything that solves or hides Cloudflare's check.

From there the owner changed direction themselves. Version 48 added a visible WebView2 window opened from the tray. Version 49 added the debug log export. Versions 50 to 52 added a 15 minute circuit breaker when Cloudflare challenges, more challenge detection, and a Copy support report. Version 53 and 54 routed requests through the browser session. Version 55 made the website window the primary app and ran the original opener script in it. Version 56 added a Mac package. Version 57 and 58 removed the native opener path and fixed the opener not appearing after sign in. Version 59 restored the full dashboard against the website session and set the delay. Version 60 added saved login fields with DPAPI protection, auto open, and a delay of 0.01 ms. Version 61 fixed the self updater with a PowerShell helper and added Mac updater binaries. Version 62 kept the website window hidden by default. Version 64 and 65 refreshed the session after 59 minutes 30 seconds, resumed opening afterwards, added an editable delay field, fixed scrolling, and cleaned Discord presence. Version 66 fixed window reveal and Start. Version 67 made the Log show only Chroma, Mystical and unique pulls. Versions 68 to 70 fixed the update repository and embedded version. Versions 71 to 73 fixed Start, Open website, renewal at 59 minutes 20 seconds via the logout page, and added Test relogin. Version 74 fixed the updater mutex handoff. Version 75 made Discord alerts Mystical only. Version 76 added a 240 theme gallery, which version 78 removed, leaving exactly five themes: red, green, blue, dark and white, with the old light theme mapped to white. Version 79 added performance diagnostics guides. Versions 80 to 85 fixed login form autofill, the one second delay, explicit field clicks, and the window stealing focus. Version 86 made updates run the Setup installer and added a status heartbeat. Versions 87 to 96 fixed the relogin and resume flow, repaint flicker, Start and Stop reliability, and saved the running intent in sessionStorage. Version 97 added the previous version picker and an opener performance change.

## 6. the v97 bug and the v98 work

Reading version 97 carefully showed a serious bug. In the opener loop in CapsuleOpener_MENU.js the delay was applied only when it was at least one millisecond. The default delay is 0.01 ms, so while the opener was idle the loop never awaited a timer and spun forever, freezing the whole website window and blocking everything after it, including Start and the bridge. This was reproduced in Node. The fix is a loop that always yields to a timer: poll every 50 ms while stopped, wait the delay when it is at least one, and wait 10 ms when an iteration did no real work. A Go test runs the loop in Node and fails if the event loop is starved.

Other v98 changes: saved custom themes can be selected again (a theme name check had reset them to dark); the previous versions list reads every page of GitHub releases, not only the newest 100; five stale tests were updated to match changes the owner made on purpose; two update tests were made relative to the current version so they stop breaking on every bump; a paste token test no longer touches the real site; release notes file docs/release-notes-v98.md; and a single workflow file, .github/workflows/release.yml, that replaces one workflow per version. It reads appVersion from src/scene.go, requires docs/release-notes-vNN.md, skips if that release exists, builds, and publishes. Rebased on the newest main, v98 is two commits ahead of main with the readme left as the owner wrote it.

The push failed: GitHub answered 403 saying Claude has no access to the repository. The owner must install or re-link the Claude GitHub App with read and write access to contents for that repository. Until then v98 exists only as a patch and a zip. Do not push straight to main unless the owner wants it released, because a push to main with a new appVersion publishes automatically.

## 7. how to rebuild a release from scratch

Clone the repository. Install Go 1.22 or newer. For Windows you need Python with pillow, and the Titan One font file saved as src/assets/TitanOne.ttf. In src, run python tools/genres.py followed by the version number, which writes the icon and the version resource. Then build with go build using the flags dash s dash w dash H equals windowsgui and the trimpath option, output TrianguletPlus-vNN.exe. Copy that exe into src/installer as TrianguletOpener.exe and build the installer module with a linker flag setting main.version to the number, output TrianguletPlus-Setup-vNN.exe. Also copy the exe to TrianguletOpener-vNN.exe so older installs can find it.

For Mac, build for both darwin arm64 and darwin amd64 with CGO off, name the binaries TrianguletPlus-mac-arm64-vNN and TrianguletPlus-mac-amd64-vNN, wrap each in an app bundle with an Info.plist whose short version and bundle version are the number, and zip both bundles together with an install.command into TrianguletPlus-mac-vNN.zip. Zip the Windows files plus release notes into TrianguletPlus-Windows-vNN.zip. Publish a GitHub release tagged vNN with the notes file as the body and all these files attached. The release workflow does all of this automatically on GitHub; it needs no secrets beyond the built in token.

To run tests, go into src and run go test dot, and node must be installed for the opener loop and dashboard syntax tests. On Linux the Windows only files do not compile, so to type check them set GOOS to windows and, if the webview module is not downloadable, point a replace line at a small stub module. Tests that need the real site or a real window cannot run in a cloud shell; always say so in the release notes.

## 8. lessons and gotchas

Check that a git fetch actually succeeds before chaining commands; one release was pushed containing only notes because a fetch failed silently. Never commit built binaries. Build scripts wipe the output folder on each run. Keep internal names (data folder TrianguletOpener, mutex name, asset names) stable so updates keep working, and publish the old named copies alongside new names. Do not request tokens. Do not build anything that hides from or solves Cloudflare. When the site shows a challenge, the person completes it in the visible window. Keep release notes honest about what was and was not verified.

## 9. what to do next

Get repository write access sorted, push the v98 branch, review it, merge it to main so the new workflow publishes v98, then watch the first run. After that consider restoring a custom theme editor button in Windows settings, which the owner may not want, and bringing the Mac build up to the website window design.

---

# part two: reference material

Part one told the story. Part two is the reference: exact commands, code shapes, file maps and checklists. Because this file is markdown, it uses code blocks and tables here. If a detail below disagrees with the repository, **the repository wins**. Everything marked "check the repo" is something I described from memory of the conversation rather than from a fresh read.

## 10. quick start for the developer in the room

1. Clone `github.com/crysticatt/crysticat-triangulet-opener`.
2. Read `README.md`, then `docs/release-notes-v97.md` and `docs/release-notes-v98.md`, then `src/scene.go` (find `appVersion`).
3. Run the tests (section 14) before changing anything, so you know the starting state.
4. Read `.github/workflows/release.yml` (section 13). That file is the single source of truth for how a release is made.
5. Make your change, bump `appVersion`, add `docs/release-notes-vNN.md`, open a pull request, merge to `main`, and the workflow publishes.

## 11. file map of `src/`

This is the package `main`, module name `triangulet-opener`, Go 1.22. File names are real; one-line purposes are from my notes, so check the repo for anything newer.

| file | purpose |
|---|---|
| `scene.go` | UI scene builder, tabs, hit ids, and **`const appVersion`** |
| `theme.go` | theme globals, `normTheme`, built-in themes (red, green, blue, dark, white) |
| `customtheme.go` | custom themes: derive a palette from Bg, Card, Accent, Text; key is `custom:<lowercase name>` |
| `speed.go` | mode normaliser (fixed, next, hunt, least, wish) |
| `hunt.go`, `odds.go`, `least.go`, `eta.go` | target selection, odds maths, least/wish choice, time estimates |
| `history.go`, `downtime.go` | history store, paused hours |
| `login.go` | login helpers, `isChallenge`, `errChallenge`, field-name guesses |
| `core.go` | `App`, `blockedError`, `isAuthFailure` |
| `auction.go` | `Hub`, auction calls |
| `update.go` | updater, `ListPreviousReleases`, `releasePage(repo, page)`, SHA-256 check |
| `browser_windows.go` | the embedded WebView2 window, tray, injection |
| `browser_bridge_windows.go` | loopback bridge with a per-launch random key |
| `browser_other.go` | stub for non-Windows builds |
| `CapsuleOpener_MENU.js` | the script injected into the signed-in page |
| `webui.go`, `webui.html` | the Mac dashboard served to the browser |
| `discord_*.go` | rich presence and the Mystical alert relay client |
| `debuglog.go`, `performance_guide.go` | debug log export, performance tips |
| `installer/` | separate tiny module, the Windows setup program |
| `tools/genres.py` | makes the Windows icon and version resource |
| `assets/` | Nunito and Titan One fonts and licence files |

Test files worth knowing: `opener_loop_test.go`, `update_test.go`, `update_pages_test.go`, `hub_test.go`, `keepawake_test.go`, `webui_test.go`, `customtheme_test.go`, `login_test.go`.

## 12. how the pieces talk (the bridge)

On Windows the dashboard and the website page are two different worlds. The Go program owns the dashboard. The page owns the cookies, the token and Cloudflare's trust. They talk like this:

1. At launch Go generates a random key and starts an HTTP listener on `127.0.0.1` with a random free port.
2. When the page shows a signed-in state (the variable `triangulet.tokenraw` exists), Go injects `CapsuleOpener_MENU.js` with the port and key baked in.
3. The script sends **status heartbeats** to the listener: running or stopped, counts, capsule name, last error.
4. Go sends **commands** back in the heartbeat replies: start, stop, set delay, select capsule or mode.
5. When the dashboard needs data from the site (inventory, coins, odds, auction) Go asks the page to do the `fetch`, because a request from inside the page looks like a normal browser to Cloudflare.
6. Every request must carry the key. Requests without it are rejected. The listener binds to loopback only.

Never expose this listener on a public interface and never log the key.

### the opener loop (the v98 fix)

This is the shape of the loop in `CapsuleOpener_MENU.js`. The old one skipped the timer whenever the delay was below 1 ms, which starved the page.

```js
const sleepMs = ms => new Promise(resolve => setTimeout(resolve, ms));
async function openLoop() {
    while (true) {
        if (!running) { await sleepMs(50); continue; }
        const started = performance.now();
        await doOpen();
        if (openDelayMs >= 1) { await sleepMs(openDelayMs); }
        else if (performance.now() - started < 2) { await sleepMs(10); }
    }
}
openLoop();
```

Rule: **every path through the loop must reach an `await` on a real timer or network call**. The Go test `opener_loop_test.go` cuts the text from `const sleepMs` to `openLoop();`, runs it in Node with a 5 second watchdog, and fails if the event loop is starved. It skips itself if `node` is missing.

### session renewal

The site's login lasts about an hour. The app renews at **59 minutes 20 seconds**:

1. Write a resume marker to `sessionStorage` saying the opener was running.
2. Navigate to `/logout`.
3. Navigate to `/login`, fill the real form with the saved username and password (typed only into the real triangulet login page), submit.
4. Land on `/stats`, see the marker, resume the opener.

The saved password is protected with Windows DPAPI. Mac uses the Keychain. Never write the password to a log or a support report.

## 13. the release workflow, step by step

File: `.github/workflows/release.yml`. It has three jobs.

```text
version      reads appVersion from src/scene.go
             outputs ver and skip
             skip=true if release vNN already exists or docs/release-notes-vNN.md is missing

windows-x64  needs: version, runs only if skip != 'true', on windows-latest
             Go 1.22, Python + pillow
             download TitanOne.ttf into src/assets
             python tools/genres.py NN
             go test .
             build TrianguletPlus-vNN.exe
             copy it to TrianguletOpener-vNN.exe  (compat name)
             build installer -> TrianguletPlus-Setup-vNN.exe
             zip -> TrianguletPlus-Windows-vNN.zip

macos        on ubuntu, CGO off
             GOOS=darwin GOARCH=arm64 and amd64
             wrap into .app bundles, Info.plist with version NN
             add install.command
             zip -> TrianguletPlus-mac-vNN.zip
             also upload TrianguletPlus-mac-arm64-vNN and -amd64-vNN raw binaries

publish      needs both builds, softprops/action-gh-release@v2
             tag_name: vNN
             body_path: docs/release-notes-vNN.md
             uploads all assets listed below
```

Release assets (seven per release):

```text
TrianguletPlus-Setup-vNN.exe
TrianguletPlus-vNN.exe
TrianguletOpener-vNN.exe
TrianguletPlus-Windows-vNN.zip
TrianguletPlus-mac-vNN.zip
TrianguletPlus-mac-amd64-vNN
TrianguletPlus-mac-arm64-vNN
```

The updater looks for these names, so **do not rename them**. The older workflows `v50` to `v97` are kept in the repo; `v97-release.yml` is set to `workflow_dispatch` only so it cannot fire by accident.

Manual build commands (for local checking, taken from the README):

```sh
cd src
python tools/genres.py 98
go build -trimpath -ldflags="-s -w -H=windowsgui" -o trianguletplus.exe .
go test .
```

Environment notes for an offline sandbox: `GOTOOLCHAIN=local GOFLAGS=-mod=mod GOPROXY=off`. The Windows-only files will not compile on Linux, so type-check them with `GOOS=windows` and a stub module in place of `go-webview` using `-modfile`.

## 14. testing

- Run `go test .` in `src/`. On Windows it runs everything. On Linux some tests are skipped or cannot build.
- `opener_loop_test.go` needs Node.
- Some tests used to hard-code "97". They now use `relVer` and `relTag` helpers relative to `appVersion`. Keep it that way: never hard-code the current version in a test.
- `TestPasteToken` points `BaseURL` at a closed port so it never touches the real site, and sleeps briefly on cleanup so the temp directory is not removed under a background goroutine.
- Nothing can open the real site or drive a real window from CI. Anything involving a live Cloudflare check, a live login or the tray must be tried by hand on a real Windows machine. Say this plainly in every release note.

## 15. configuration and data

- Folder: `%appdata%\TrianguletOpener` on Windows. The old name is deliberately kept so updates keep logins and settings.
- Files inside: `config.json`, history, pull log, debug log, backups.
- Settings you can see in the app: auto open, delay in milliseconds (decimals allowed, `0.01` means as fast as the browser allows), theme, Discord options, update on or off, previous versions picker, export debug log, copy support report, test relogin.
- Themes: exactly five built in (red, green, blue, dark, white). The old name `light` maps to `white`. Custom themes are stored by name and looked up by `normTheme`; an unknown name falls back to `dark`.

## 16. the updater in detail

1. Ask `api.github.com/repos/crysticat/Triangulet-Plus/releases` for the newest release. If that repository has nothing, fall back to the older repository.
2. Pick the asset for this platform and compare versions.
3. Download it, compute SHA-256, compare against the digest GitHub reports. **Refuse on mismatch.**
4. Run the versioned Setup installer. The new process waits for the old one through the single-instance mutex, then takes over.
5. **Previous versions picker:** `ListPreviousReleases` reads pages 1 to 5 at `per_page=100`, stopping early when a page has fewer than 100. Choosing an old version installs it and **turns auto-update off**, so the app does not jump straight back up.

## 17. Cloudflare: the line we do not cross

The site sits behind Cloudflare's "Just a moment" check. A plain HTTP client gets a 403 and the check page. History: v44 to v47 tried to work around this with token pasting, clipboard pickup, a bookmarklet and a userscript. None of it can fix a block on every request, and a hidden browser meant to slip past the check was declined. The accepted answer is architectural: show the **real site in a visible window** and let the person complete any check themselves.

What the code does and does not do:

- It detects a challenge: `isChallenge(status, Cf-Mitigated header, body)`.
- It labels it honestly ("blocked by Cloudflare", not "wrong password"). Earlier versions called every 403 a bad token; do not go back to that.
- It stops hammering: a **15 minute shared cooldown** (circuit breaker) after a challenge.
- It never solves, spoofs, hides from or automates around the check. Do not add that, whoever asks.

## 18. Discord

- **Rich presence** needs the Discord desktop app. It shows "opening capsules" and the total.
- **Mystical alerts** go through a Cloudflare Worker, `docs/cloudflare-discord-relay-v75.js`. The Discord webhook URL lives only in the Worker's secret `DISCORD_WEBHOOK_URL`. It must **never** be put in the app or the repo.
- Alerts are Mystical only (since v75).

## 19. writing a release note

Every release needs `docs/release-notes-vNN.md`, and the reply to the owner must also contain the same text in a copy-and-paste code block. Keep the owner's voice: short, plain, honest. Template:

```md
## triangulet plus vNN

### fixed
- what was broken and what changed, one line each

### added
- new things, one line each

### tests
- what the build checks

### notes
- what could not be verified (live site, real window, tray)
- cloudflare verification is still manual; automatic code signing is not configured
```

The README is written lowercase and human on the owner's request. Do not restyle it without being asked; the owner's own README commits win over any rewrite of mine.

## 20. pitfalls checklist

- Do not hard-code a version number in tests.
- Do not rename asset files, the data folder, or the mutex name.
- Do not commit built binaries.
- Confirm `git fetch` and `git push` actually succeeded before reporting success. One earlier release was pushed with only notes because a fetch failed quietly.
- A push to `main` with a new `appVersion` **publishes automatically**. Use a branch and a pull request unless a release is intended.
- Build scripts wipe their output folder. Rebuild everything before packaging.
- When a hit target is registered in the UI scene, the topmost one wins; register scroll areas before their rows.
- Keep Windows-only code behind `_windows.go` file names so the Mac and Linux builds compile.
- Never request, store or paste user tokens or passwords in chat or in logs.
- The Mac build is the old browser-dashboard design. Say so honestly in docs.

## 21. state of things right now (5 december 2026)

- Latest published release: **v97**.
- **v98** exists only as local commits, two commits ahead of `main` (`c38e2d6`), plus a patch and a zip sent earlier. Those predate the rebase and still include a README restyle commit that was dropped in favour of the owner's own README.
- v98 contents: opener freeze fix with a Node-based test, custom themes selectable again, previous versions list reads all pages, stale tests fixed, `release.yml` single workflow, `docs/release-notes-v98.md`.
- **Blocker:** every push from the assistant fails with 403 because the Claude GitHub App lacks write access. The owner has to grant the app read and write access to repository contents. Until then, a human must apply the patch.
- `release.yml` has never run on GitHub. Watch its first run closely: the likely failure points are the font download step, the version-reading step, and the asset upload names.
- Open ideas, unanswered by the owner: restore the Windows custom-theme editor button; bring the Mac build up to the website-window design; set up real code signing.

## 22. if you only remember five things

1. The Windows app is a real website window plus an injected opener script plus a native dashboard, joined by a keyed loopback bridge.
2. The opener loop must always yield to a timer.
3. Cloudflare is the site's choice; show the real page and let the user pass it.
4. One workflow, `release.yml`, builds seven assets from `appVersion` and `docs/release-notes-vNN.md`.
5. Keep asset names, folder name and the owner's rules stable, and always give release notes in a code block.
