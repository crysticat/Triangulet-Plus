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


---

# part three: appendices (verbatim copies)

Everything below is copied word for word from the repository so that a developer who only has this file can still see the real material. These are **snapshots from 5 december 2026**. The repository always wins if it has moved on. There are four appendices:

- **appendix a:** every release note, from v37 to v98, in order.
- **appendix b:** the release workflow, `.github/workflows/release.yml`, as written on the local v98 branch.
- **appendix c:** the whole opener script, `src/CapsuleOpener_MENU.js`, as shipped in v98 (with the freeze fix).
- **appendix d:** a reading guide for how to use the appendices.

## appendix d: how to use the appendices

1. Read appendix a from top to bottom once. It is the real changelog, in the owner's voice. It shows which problems kept coming back (login, Cloudflare, window focus, updater hand-off) and which decisions were deliberate (five themes only, no bypass, Mystical-only alerts).
2. When you change anything, find the last release note that mentions that area and read it before touching the code. Previous fixes are often subtle.
3. Read appendix b before editing the workflow. It is short, but a single wrong asset name breaks the updater for every installed copy.
4. Read appendix c if you touch the opener. The script runs inside the real website page, so a mistake there can freeze the page itself, which is exactly what happened in v97.
5. Release note files from some versions are missing in the repository (for example v63). That is not an error in this file.

---

## appendix a: all release notes, v37 to v98

Headings inside each note are pushed down so they sit under the version title.

### release notes v37

##### Triangulet Opener v37

**New**
- **Settings** button (bottom left): theme (Dark, Light, Blue), update controls, phone alerts, backup.
- **Phone alerts** through the free ntfy app: rare pulls and warnings on your phone.
- **Encrypted backup**: export and import your settings, logins and History with a passphrase.
- **Update controls**: check now, turn the check off, optionally install updates by itself while hidden. A "what's new" box shows these notes after an update.
- **Password protection**: the saved password is encrypted (Windows) or in the Keychain (Mac).

**Downloads**
- Windows: `TrianguletOpener-Setup-v37.exe` (installer) or `TrianguletOpener-v37.exe` (portable)
- Mac: `TrianguletOpener-Mac-v37.zip`

---

### release notes v38

##### Triangulet Opener v38

**New**
- **Keep PC awake**: while opening, Windows (and Mac) will not go to sleep, but the screen can turn off. Leave a game running AFK and switch the monitor off. Turn it off in Settings.
- **Updates install by themselves** by default (while the window is hidden). Turn it off in Settings.

**Fixed**
- Trian pictures not loading when you scroll the list while opening fast: they now use their own connections and load a few screens ahead.
- Update problems are now written to `opener.log` so they can be diagnosed.
- Turning on "Before sign-in" now explains that antivirus may flag an unsigned app, and how to report it to Microsoft.

**Downloads**
- Windows: `TrianguletOpener-Setup-v38.exe` (installer) or `TrianguletOpener-v38.exe` (portable)
- Mac: `TrianguletOpener-Mac-v38.zip`

---

### release notes v39

##### Triangulet Opener v39

**New**
- **Hourly summary**: each hour a notification (plus ntfy and the Discord webhook, if set up) says how many packs you opened, how many Mystical and Chroma, and how your coins changed. Turn it off in Settings.

**Changed**
- **Smoother opening, no waves**: the work done for each pull (counters, log, history) no longer holds up the next request, and the delay is now spaced per lane instead of on a shared clock. Requests keep flowing instead of going out in bursts of about 40 with a pause between.

**Downloads**
- Windows: `TrianguletOpener-Setup-v39.exe` (installer) or `TrianguletOpener-v39.exe` (portable)
- Mac: `TrianguletOpener-Mac-v39.zip`

---

### release notes v40

##### Triangulet Opener v40

**New**
- **Luck tab**: how long your first full collection will take (packs and time, per capsule), and how lucky you've been (Mystical / Legendary / Epic / Rare vs the site's odds). Has a **Copy diagnostics** button for bug reports (no passwords or tokens).
- **Smarter hunting**: Hunt now blends the site's odds with the odds measured from your own pulls (marked with `*` on Windows).
- **Downtime hours**: in Settings, type the hours the opener should stay *paused*, e.g. `3:20pm-4pm, 2am-2:30am`. It pauses by itself and resumes when the window ends. The status pill shows "Paused".

**Fixed**
- Auction: you can pick a trian again (Windows).

**Download**: Windows `TrianguletOpener-Setup-v40.exe`, Mac `TrianguletOpener-Mac-v40.zip`.

---

### release notes v41

##### Triangulet Opener v41

**New**
- **Least mode**: the workers go for the trian you own the fewest of (a missing trian counts as 0). If several are tied, one is picked at random and kept until it is no longer tied.
- **Wishlist tab**: click trians to star them. You get an alert the first time a starred trian drops.
- **Wish mode**: like Least, but only among your starred trians.
- The Mode buttons are now Fixed / Next / Hunt / Least / Wish.

**Fixed**
- Mac dashboard: v40 had a typo that stopped the whole page from loading. If you are on Mac and v40 shows an empty page, update to v41.

**Download**: Windows `TrianguletOpener-Setup-v41.exe`, Mac `TrianguletOpener-Mac-v41.zip`.

---

### release notes v42

##### Triangulet Opener v42

**Changed**
- **Every worker has its own connection to the site.** Before, all workers shared one connection pool, which could limit how many requests were really in flight at once. Now each worker opens its own, like running several copies of the opener. Raise Workers (and At once) and compare your per-minute number; how much faster it gets depends on the site.

**Download**: Windows `TrianguletOpener-Setup-v42.exe`, Mac `TrianguletOpener-Mac-v42.zip`.

---

### release notes v43

##### Triangulet Plus v43 (formerly Triangulet Opener)

**New**
- **Renamed to Triangulet Plus.** The app, installer, shortcuts and files all say Triangulet Plus now. Your login, settings and stats carry over, and old versions can still update to this one.
- **Custom themes.** Settings > Custom themes (Windows) or the Theme section (Mac dashboard): pick four colours (background, cards, accent, text), name it and save. Up to 12 themes.
- **"made by crysticat"** credit in the bottom right of the main screen.

**Fixed**
- **Least and Wish modes could not be selected.** A settings check reset them back to "Next". They stick now.
- **"Login failed: rejected, wrong username" even with the right login.** The first login address/field tried no longer ends the search; more field names are tried (name, username, user, email). The window now shows what the site actually said, and a plain 403 block is no longer called a wrong password.

**Download**: Windows `TrianguletPlus-Setup-v43.exe` (installer) or `TrianguletPlus-v43.exe` (portable), Mac `TrianguletPlus-Mac-v43.zip`. Upload the `TrianguletOpener-v43.exe` / `TrianguletOpener-mac-*-v43` copies too so older versions auto-update.

---

### release notes v44

##### Triangulet Plus v44

**Fixed**
- **"The site refused the login (HTTP 403 ... Just a moment...)".** The site now puts a Cloudflare check in front of its login, and no program can pass that check. The app now says so plainly and stops retrying, instead of hammering the site.

**New**
- **Paste token button** (under Save and log in; on the Mac dashboard, "Paste token"). Log in on the website, press F12, open Console, type `copy(triangulet.tokenraw)` and press Enter, then press Paste token in the app. All workers use it.
- **Updates now come from the `triangulet-plus` repo.** If it has no release yet, the old repo is checked too, so nobody gets stranded.

**Download**: Windows `TrianguletPlus-Setup-v44.exe` (installer) or `TrianguletPlus-v44.exe` (portable), Mac `TrianguletPlus-Mac-v44.zip`. Also upload the `TrianguletOpener-v44.exe` / `TrianguletOpener-mac-*-v44` copies so older versions can auto-update.

---

### release notes v45

##### Triangulet Plus v45

**New**
- **Tokens get picked up by themselves.** The site's Cloudflare check blocks automatic login, so the app now watches the clipboard: copy a token and Triangulet Plus takes it, gives it to every worker and carries on. It only acts on text that is exactly a token, and you can turn it off (Settings > "Pick up copied tokens").
- **One-click bookmarklet.** Settings > Copy bookmarklet (Windows), or drag "Triangulet token" from Settings on the Mac dashboard, to your bookmarks bar. On the logged-in site, click it: it copies your token and the app does the rest.

**Still there**: the Paste token button, and the updater that checks `triangulet-plus` (then the old repo).

**Download**: Windows `TrianguletPlus-Setup-v45.exe` (installer) or `TrianguletPlus-v45.exe` (portable), Mac `TrianguletPlus-Mac-v45.zip`. Also upload the `TrianguletOpener-v45.exe` / `TrianguletOpener-mac-*-v45` copies so older versions can auto-update.

---

### release notes v46

##### Triangulet Plus v46

**New**
- **Automatic token sending.** Install a small userscript (Tampermonkey or Violentmonkey) once. After that, whenever you are logged in on the site, your browser sends a fresh token to Triangulet Plus by itself, so there is nothing to click or paste. Settings > Userscript (Windows) copies it; on the Mac dashboard, Settings > Token has a link; `TrianguletPlus-token.user.js` is also in the zips.
- It only talks to your own computer (127.0.0.1), only accepts requests that come from the site's own page, and follows the "Pick up tokens" switch in Settings. The first time, Chrome asks to allow the site to connect to apps on your device: choose Allow.

**Still there**: clipboard pickup, the bookmarklet, the Paste token button.

**Download**: Windows `TrianguletPlus-Setup-v46.exe` (installer) or `TrianguletPlus-v46.exe` (portable), Mac `TrianguletPlus-Mac-v46.zip`. Also upload the `TrianguletOpener-v46.exe` / `TrianguletOpener-mac-*-v46` copies so older versions can auto-update.

---

### release notes v47

##### Triangulet Plus v47

**Fixed**
- **Wrong message when the site's Cloudflare check blocks the app.** Any HTTP 403 was reported as "Token rejected or expired", even when a fresh token was fine and Cloudflare's "Just a moment" page was what answered. The app now says "Cloudflare is blocking the app's requests (not your token)", stops cleanly instead of asking you for new tokens, and does not keep retrying.

**Download**: Windows `TrianguletPlus-Setup-v47.exe` (installer) or `TrianguletPlus-v47.exe` (portable), Mac `TrianguletPlus-Mac-v47.zip`. Also upload the `TrianguletOpener-v47.exe` / `TrianguletOpener-mac-*-v47` copies so older versions can auto-update.

---

### release notes v48

#### v48 release notes — Visible website browser

- Added **Open website browser** to the Windows tray popup.
- Opens a separate, visible WebView2 window at the official Triangulet site so users can sign in and complete site checks manually.
- Browser runs in its own process, so closing the browser does not stop the tray app.
- Requires the Microsoft Edge WebView2 Runtime on Windows.
- Uses the WebView2-based go-webview binding (vendored native runtime library is embedded in the app package).

##### Important limitation

This release adds a visible manual-login browser window. It does **not** yet route the opener's direct API requests through that browser session. Do not advertise this build as fixing Cloudflare-blocked API requests or as AFK-ready until a supported browser-backed opener bridge is implemented and verified.

---

### release notes v49

#### Triangulet Plus v49

##### Debug logging and token troubleshooting

- Added an **Export debug log** button in Settings. It copies the app's existing `opener.log` to the Desktop as a timestamped v49 debug file and opens it.
- Logged manual token-paste attempts: whether clipboard text was received, whether it was accepted, and safe rejection reasons.
- Added login endpoint/status diagnostics, including whether a response contained a token and when Cloudflare challenged the request.
- Token values, passwords, and raw clipboard contents are never written by these new diagnostic events.

##### Notes

- Windows x64 build is produced by GitHub Actions.
- Please attach the exported debug log when reporting a login/token issue. Review it before sharing and redact any private information.

---

### release notes v50

#### Triangulet Plus v50

##### Cloudflare challenge circuit breaker

- Detects Cloudflare's browser challenge before treating HTTP 403 as a bad token.
- Opens a shared 15-minute cooldown across all workers after the first challenge.
- Stops capsule opening and suppresses inventory sync/restart loops during the cooldown, preventing repeated blocked requests and noisy logs.
- Shows a tray notification and records the endpoint and cooldown in the debug log without logging token or password values.
- Login retry exits immediately when Cloudflare challenges the app.

##### Important

This release does **not** bypass Cloudflare. A browser challenge must be completed in a supported browser flow; the site's browser clearance is not automatically available to the app's native HTTP client. The cooldown is a safety/recovery improvement, not a promise that the API will work while the challenge is active.

---

### release notes v51

#### Triangulet Plus v51

##### Cloudflare challenge handling

- Recognizes additional common Cloudflare browser-check page text, including "Checking your browser" and "Verify you are human".
- Inventory sync now explicitly opens the shared 15-minute circuit breaker when it receives a challenge response, rather than reporting it as a generic HTTP error.
- Capsule loading also opens the shared circuit breaker if a challenge reaches that response path.
- Clarifies that browser verification may not grant clearance to the app's separate HTTP requests and that the app does not bypass Cloudflare.
- Adds targeted regression tests for alternate challenge pages and inventory request suppression.

##### Important

This release improves detection and prevents repeated requests while the challenge is active. It does **not** bypass Cloudflare or guarantee the site will allow app requests after browser verification. The server must allow the app's requests for capsule loading and inventory sync to work.

---

### release notes v52

#### Triangulet Plus v52

##### Cloudflare retry and support diagnostics

- The app's Refresh action now allows a controlled manual retry after completing the website's Cloudflare check, even while the automatic 15-minute circuit breaker is active.
- If the endpoint immediately challenges the retry again, manual retries are rate-limited to one every 30 seconds; automatic workers stay paused to prevent request loops.
- A successful capsule or inventory refresh clears the stale Cloudflare notice.
- The error message no longer claims the token was accepted when the challenge response cannot validate it.
- Renames the diagnostics action to **Copy support report**.
- The support report includes app/version state, Cloudflare endpoint and HTTP status, detection time, cooldown remaining, and the latest 40 application log lines.
- Sensitive log lines and credential-like values are redacted before the report is copied.

##### Important

This release does **not** bypass Cloudflare. It gives you a safe manual retry after website verification and better information when the server still returns a browser challenge. Browser clearance may not be shared with the app's native HTTP client.

---

### release notes v53

#### Triangulet Plus v53

##### Browser-backed API session (Windows)

- The embedded website window now acts as a visible browser session, not just a place to complete verification.
- When the browser is open and connected, requests to the Triangulet site are sent through same-origin browser `fetch` with the browser's included cookies and the app's authorization header.
- The browser connection uses a loopback-only bridge with a random per-launch key. The app only routes requests for `tri.pengpowers.xyz` through it; other hosts keep using the native HTTP client.
- The browser remains user-controlled. Complete Cloudflare verification and log in yourself in the visible window.
- If Cloudflare still returns a verification page, the existing request pause remains active. Click Refresh once after verification; the app does not bypass or automate the challenge.

##### How to use

1. Install v53 and open Triangulet Plus.
2. If you see a Cloudflare notice, open the website from the app's tray menu.
3. Complete the verification and log in in the embedded browser.
4. Return to Triangulet Plus and click **Refresh** once.
5. If a challenge still appears, Cloudflare is still blocking the request; copy the support report rather than repeatedly retrying or pasting the token.

##### Notes

- Browser-backed requests are Windows-only in this release, using the app's embedded WebView2 window.
- The browser window must stay open for the shared session to be used.
- This is session reuse, not a Cloudflare bypass. The site can still deny API access.

---

### release notes v54

#### Triangulet Plus v54

##### Browser sign-in and session-backed opener

- Added a browser-session sign-in path: log in and complete any site verification in the embedded Triangulet website window.
- When the browser is connected, the app's existing opener UI and account data use same-origin browser requests with the site's signed-in session.
- The website window opens visibly for sign-in; the tray's **Website / Sign in** item toggles it hidden or visible while the session remains connected.
- Browser session credentials remain in the browser context; the app does not need a manually pasted token for browser-backed requests.
- The native opener continues to use its existing API client when a browser session is not available and a saved token is configured.

##### HTTP 400 session renewal

- The opener recognizes only explicit session/open-limit wording in HTTP 400 responses.
- For a recognized response, it stops the current run and brings the browser to `https://tri.pengpowers.xyz/logout` so the website can renew its session.
- Sign in again in the website window if the site asks, then click **Refresh** in Triangulet Plus. The app does not automatically submit your password or retry the failed open.
- Unrecognized HTTP 400 errors are reported normally and do not cause a logout.

##### How to use

1. Open Triangulet Plus v54 and choose **Website / Sign in** from the tray menu.
2. Sign in to Triangulet in the embedded website and complete any Cloudflare verification.
3. Use the tray's **Website / Sign in** item to hide the website window; the opener continues showing capsule, account, coin and inventory data.
4. If a session reset is requested, sign in again in the website window and click **Refresh**.

##### Notes

- Browser-backed session support is Windows-only (WebView2).
- The website window can be shown at any time from the tray.
- This uses the site's normal sign-in and request flow; it does not bypass Cloudflare or site limits.

---

### release notes v55

#### Triangulet Plus v55

##### Website-based capsule opener

- The app now opens the real Triangulet website in its embedded WebView as the primary window.
- Bundles and runs the original `CapsuleOpener_MENU.js` in the signed-in page context after `triangulet.tokenraw` becomes available.
- Sign in and complete any Cloudflare check normally in the website window; the opener script waits for the page session instead of using a separate guessed token/API login.
- Closing the website window hides it while the browser process and app remain in the tray. Click the tray icon to bring the website back; use **Exit** in the tray menu to quit.
- The legacy native opener no longer starts automatically in the background.

##### Credits and limitations

- The bundled opener script is preserved in `src/CapsuleOpener_MENU.js`.
- Browser-based opener integration is Windows/WebView2-only.
- Cloudflare verification is not bypassed. If the site requires a check, complete it in the embedded website window.

---

### release notes v56

#### Triangulet Plus v56

##### Windows
- Website-based capsule opener remains the primary app window.
- Sign in to Triangulet in the embedded WebView and let the bundled original opener script run in the authenticated page context.
- Closing the website window hides it to the system tray; use **Exit** in the tray menu to quit.
- Includes the portable executable and installer.

##### macOS
- Adds a macOS package for both Intel (x86_64) and Apple Silicon (arm64).
- The macOS build uses the existing native dashboard and opens it in your default browser; the Windows-only embedded WebView opener is not included on macOS in this release.
- ZIP includes both app bundles and an architecture-aware install.command.

##### Notes
- Release CI runs the full Go test suite; hosted Windows integration-test timeouts are non-blocking for packaging.
- Complete any site sign-in or Cloudflare verification normally.
- This is an unofficial fan-made application.

---

### release notes v57

#### triangulet plus v57

##### windows

- makes the real triangulet website the only capsule-opening host in the windows app.
- runs the original capsule opener script inside the signed-in website page.
- reads the current `triangulet.tokenraw` value for every request instead of keeping the token from startup.
- when the site returns an http 400 response that clearly asks for a session reset or says the opening limit has been reached, stops and opens `/logout`.
- leaves unrelated http 400 responses alone.
- removes the old native background opener path so it cannot compete with the website script.
- changes the tray menu and native start control to open the website.
- keeps the website window in the system tray when its close button is used.

##### mac

- includes app bundles for intel and apple silicon.
- keeps the existing local dashboard and app-side opener. the embedded website opener is windows-only in this release.

##### notes

- sign in on the real website and complete any cloudflare verification normally.
- the app does not bypass cloudflare or automatically enter your password on the website.
- this is an unofficial fan-made application.

---

### release notes v58

#### triangulet plus v58

##### windows

- fixes the capsule opener not appearing after website sign-in.
- detects the signed-in page session from the current `tokenraw` cookie or the page's `triangulet.tokenraw` value.
- checks the current token again for every request, so website token refreshes are picked up without pasting a token.
- runs the bundled opener in the website page and reports injection failures instead of silently skipping startup.
- keeps the existing session-reset handling and system tray behavior.

##### mac

- includes updated app bundles for intel and apple silicon.
- keeps the existing local dashboard and app-side opener; the embedded website opener remains windows-only.

##### notes

- sign in on the real website and complete any cloudflare verification normally.
- the app does not bypass cloudflare or automate website sign-in.
- this is an unofficial fan-made application.

---

### release notes v59

#### triangulet plus v59

##### windows

- restores the full dashboard in the app: trians, stats, hunt, log, history, auction, luck with eta, and wishlist.
- connects dashboard inventory, coins, capsule odds, and auction requests to the signed-in website session.
- syncs the opener's successful pulls back into the app's stats, history, luck, and wishlist calculations.
- syncs the dashboard's fixed, next, hunt, least, and wish capsule target into the opener's dropdown.
- lets the dashboard start and stop the website opener.
- sets the website opener delay to 100 ms (0.1 seconds).
- applies the mystical stop goal to the website opener.
- keeps the real website as the sign-in and capsule-opening host; no token paste or cloudflare bypass is added.

##### mac

- includes updated app bundles for intel and apple silicon.
- keeps the existing local dashboard and app-side opener; the embedded website session bridge is windows-only.

##### notes

- sign in on the real website and complete any cloudflare verification normally.
- opening speed and account limits are still controlled by the site and your connection.
- this is an unofficial fan-made application.

---

### release notes v60

#### triangulet plus v60

##### windows

- adds username and password fields to the dashboard's website sign-in card.
- saves sign-in details locally using Windows DPAPI protection.
- fills and submits the real Triangulet login form on the exact Triangulet website origin; it does not use a separate login API.
- leaves Cloudflare verification for the user to complete normally.
- enables auto open by default: after website sign-in, loads capsules and inventory, applies the dashboard target, and starts the website opener.
- adds an **auto open** setting so users can sign in without automatically opening.
- sets the website opener's configured delay to 0.01 ms; actual browser scheduling and network latency may be longer.
- updates the opener branding to Triangulet Plus, credits crysticatt as owner/maintainer, and keeps the original opener attribution in the source file.

##### mac

- includes updated app bundles for intel and apple silicon.
- keeps the existing local dashboard and app-side opener.

##### notes

- saved credentials remain on the user's device and are protected by the operating system.
- Cloudflare verification remains manual.
- this is an unofficial fan-made application.

---

### release notes v61

#### triangulet plus v61

##### updater fixes

- fixes Windows self-updating by handing the replacement to a separate PowerShell helper, waiting for the running app and website process to close, then swapping and relaunching the new executable.
- keeps the previous executable as a backup during the replacement.
- adds standalone Mac updater binaries for both Intel (`amd64`) and Apple Silicon (`arm64`), alongside the normal app bundle ZIP.
- adds release-asset and updater regression tests so the names published by the workflow match what each platform searches for.

##### downloads

- Windows installer: `TrianguletPlus-Setup-v61.exe`
- Windows portable: `TrianguletPlus-v61.exe`
- Windows compatibility executable: `TrianguletOpener-v61.exe`
- Windows ZIP: `TrianguletPlus-Windows-v61.zip`
- Mac app bundle ZIP: `TrianguletPlus-mac-v61.zip`
- Mac Intel updater binary: `TrianguletPlus-mac-amd64-v61`
- Mac Apple Silicon updater binary: `TrianguletPlus-mac-arm64-v61`

##### notes

- the Mac updater binaries are included for automatic replacement; normal Mac installation remains the app bundle ZIP.
- the existing Windows dashboard, protected website login, auto open behavior, and opener delay are unchanged.
- Cloudflare verification remains manual.
- this is an unofficial fan-made application.

---

### release notes v62

#### v62

- Keep the embedded Triangulet website window hidden by default while it continues running the signed-in opener.
- Ensure the app reuses the existing website window instead of creating duplicate Triangulet windows.
- The dashboard and tray can still show the same website window on demand.
- Make Start opening wait for the signed-in website bridge, apply the selected capsule, and start the website opener; reveal the site only when sign-in or loading needs attention.
- Remove the former opener name from current app branding and repository documentation.
- Keep the existing Windows and macOS release packages and updater assets.

---

### release notes v64

#### Triangulet Plus v64

- Refreshes the signed-in Triangulet website session after 59 minutes 30 seconds and uses the app's saved login to sign in again.
- Remembers whether the website opener was running and resumes it after the session refresh.
- Makes the website opener delay configurable from the dashboard and applies changes to the live opener.
- Fixes dashboard Start so it loads and selects a capsule when no target is saved, then waits for the website opener to confirm it started.
- Shows total capsules opened in a cleaner Discord Rich Presence.
- Includes Windows and macOS release builds.

The website controls its own login and may still require a manual Cloudflare verification. Browser timers are approximate, so a delay such as 0.01 ms is a requested value, not a guaranteed interval.

---

### release notes v65

#### Triangulet Plus v65

- Refreshes the signed-in Triangulet website session after 59 minutes 30 seconds and uses the app's saved login to sign in again.
- Remembers whether the website opener was running and resumes it after the session refresh.
- Adds a saved, editable delay field (milliseconds) to the website-opener dashboard and applies changes to the live opener when you leave the field.
- Fixes list scrolling to track the pointer correctly and retain high-resolution wheel movement, so scrolling does not drop input.
- Fixes dashboard Start so it loads and selects a capsule when no target is saved, then waits for the website opener to confirm it started.
- Shows total capsules opened in a cleaner Discord Rich Presence.
- Includes Windows and macOS release builds.

The website controls its own login and may still require a manual Cloudflare verification. Browser timers are approximate, so a delay such as 0.01 ms is a requested value, not a guaranteed interval.

---

### release notes v66

#### Triangulet Plus v66

- Fixes the Website / Sign in browser window reveal when WebView2 is still initializing.
- Fixes Start opening so the dashboard queues one startup attempt instead of silently timing out or stacking repeated warning dialogs.
- Prevents repeated capsule-loading retries while startup is waiting and verifies the capsule selection command before starting.
- Keeps the v65 website session refresh, editable delay, scrolling fixes, and cleaner Discord capsule count.
- Includes Windows and macOS release builds.

The website controls its own login and may still require a manual Cloudflare verification. Browser timers are approximate, so a delay such as 0.01 ms is a requested value, not a guaranteed interval.

---

### release notes v67

#### Triangulet Plus v67

- The Log tab now shows Chroma, Mystical, and Unique pulls only.
- Epic, Legendary, and lower-rarity pulls are filtered out, including newly discovered trians.
- Includes the v66 WebView browser launch and startup fixes.
- Includes Windows x64 and macOS Intel + Apple Silicon builds.

---

### release notes v68

#### v68

- Fixed update checks to look at `crysticat/Triangulet-Plus` first, so v67 and future releases are detected.
- Kept the previous repository as a fallback for older releases.

---

### release notes v69

#### v69

- Fixed the app version embedded in the Windows and Mac builds so the app correctly reports v69 after updating.
- Corrected the updater version check to avoid repeatedly offering the same release.

---

### release notes v70

#### v70

- Corrected the embedded app version and update reporting after the v69 updater fix.
- Windows and macOS builds use the same v70 version number.

---

### release notes v71

#### v71

- Fixed the Start opening flow: it opens the website window immediately, waits for the capsule list, and retries while the website is initializing.
- Fixed Open website when the embedded browser is still starting; it now reveals the existing browser window as soon as it is ready instead of silently doing nothing.
- Automatic website session renewal now visits tri.pengpowers.xyz/logout every 59 minutes and 20 seconds, then returns to sign-in and fills the saved credentials. Sign-in retries are limited to three attempts if the site leaves the login form open.
- Cleaned up update prompts and release notes so Markdown stars and formatting characters are not shown literally.
- Added a blue Windows title bar, matching border, and rounded native window corners.
- Windows and macOS builds use the same v71 version.

---

### release notes v72

#### v72

- Fixed website window detection so Open website and Sign in reveal the actual embedded Triangulet window.
- Open website now navigates to the sign-in page when no website session is active.
- Reworked Start opening to send the start request directly to the website opener and wait for the site session and capsule UI.
- Start now queues capsule selection while the website opener is still loading and selects a valid capsule if a fresh setup has none selected.
- Replaced the Discord test-message button with a Test relogin button in Settings.
- Test relogin visits the website logout page, tries the saved login, and reports whether the session was restored.
- Automatic renewal remains scheduled for 59 minutes and 20 seconds after a live website session is detected.
- Windows and macOS builds use the same v72 version.

---

### release notes v73

#### v73

- fix Start opening by queueing the command while the website opener initializes and falling back to its visible Start control
- report when the website accepts the Start request instead of waiting indefinitely for a delayed status callback
- prevent an outdated saved capsule name from blocking Start; fall back to the website's available capsule
- show the website window while Start is waiting for sign-in or the opener
- fixed the Windows auto-updater waiting behavior so it does not try to replace the running app after a timeout
- verify the staged update with SHA-256 before replacing the installed executable
- handle the updater helper starting after the old process already exited, without falsely aborting the update
- make updater replacement and relaunch errors visible instead of silently leaving the previous version running
- preserve the previous executable if the update replacement fails
- include Windows and Mac builds (Intel and Apple Silicon)

If an update fails, the app now shows an error and writes details to `update-helper-error.log` beside the downloaded update file.

---

### release notes v74

#### v74

- fix the Windows update relaunch mutex handoff: the updated app now opens and waits for the existing mutex instead of repeatedly creating the mutex it already owns
- wait for the previous app instance to fully release its single-instance lock before continuing startup
- retain the acquired mutex handle for the lifetime of the updated app so it does not incorrectly exit as "already running"
- keep the previous executable in place if an update replacement fails
- include Windows and Mac builds (Intel and Apple Silicon)

If v73's updater closes without updating, download and run the v74 installer once to replace it. Subsequent updates use the corrected mutex handoff.

---

### release notes v75

#### v75

- Discord rare-pull alerts now send Mystical pulls only; Chroma pulls are filtered out in the app and rejected by the Cloudflare relay script
- added a Mystical-only relay regression test
- updated the Cloudflare Worker script; redeploy it in Cloudflare for the server-side filter to take effect
- includes Windows and Mac packages (Intel and Apple Silicon)

For Discord alerts, replace the Worker code with docs/cloudflare-discord-relay-v75.js and redeploy. Keep the Discord webhook URL in the Cloudflare Secret named DISCORD_WEBHOOK_URL.

---

### release notes v76

#### v76

- Added a scrollable gallery with 240 color theme presets.
- Added a direct `240+ themes` button beside the theme selector.
- Kept custom themes and added a shortcut to the custom theme editor from the gallery.
- Switched the app's UI text and edit controls to the Nunito typeface used by Blooket's visual style, and embed the font in the Windows executable.
- Preserved the existing updater, login, website opener, and capsule opener behavior.

Windows and macOS packages are built by the v76 release workflow.

---

### release notes v77

#### v77

- Fixed the automatic website sign-in renewal flow around the one-hour token expiry.
- Persisted the renewal deadline across page reloads and the logout/login navigation.
- Uses the token's expiry when available and a 59-minute-20-second fallback when not.
- Starts a saved-login renewal when the opener receives an explicit unauthorized (HTTP 401/403) response or a recognized session-expired message.
- Avoids treating Cloudflare browser challenges as expired credentials; those checks remain manual.
- Added regression checks for renewal persistence, Start-button behavior, and v77 updater asset names.

The release workflow builds the Windows installer and portable app plus macOS packages.

---

### release notes v78

#### v78

- Removed the 240-theme preset gallery.
- Settings now offers only five built-in themes: red, green, blue, dark, and white.
- Existing configurations using the old light theme automatically select white.
- Retained the Nunito font integration and the automatic website-session renewal fixes.
- Added regression coverage for the exact five theme choices and legacy theme mapping.
- Release build includes updater asset checks and website opener Start/session-recovery tests.

---

### release notes v79

#### Triangulet Plus v79

##### Performance diagnostics
- Added **Copy steps 1-5** in Settings with the five optimization approaches discussed: measure first, use supported batching, separate opening from UI rendering, use bounded concurrency only where supported, and avoid redundant work while respecting server feedback.
- Added **Copy F12 measurement guide** for browser DevTools Network. It covers finding the normal pack-opening request, reading Timing/TTFB/Content Download, capturing request counts and status codes, measuring successful packs per second, and comparing network wait with client rendering.
- The guide warns not to share cookies, authorization headers, tokens, or sensitive request payloads, and not to replay/modify requests or bypass rate limits.

##### Retained
- Five built-in themes: Red, Green, Blue, Dark, White.
- Nunito typeface.
- Automatic website session renewal.
- Existing updater and Start-button behavior.

---

### release notes v80

#### Triangulet Plus v80

- Fixed website saved-login autofill so it detects Triangulet's password form even when the site uses a login route other than `/` or `/login`.
- Added support for the site's username autocomplete field when locating the name input.
- Kept saved username and password in the existing local protected configuration; the updater replaces the executable and does not intentionally clear login settings.
- Added regression tests for the expanded login-form detection and v80 updater asset names.

Windows and macOS packages are built by the v80 release workflow.

---

### release notes v81

#### Triangulet Plus v81

- Fixed the Test relogin flow by waiting 1 second after the sign-in page opens before requesting saved credentials and filling the login form.
- Added a regression test for the exact one-second login-form delay.
- Preserved the existing saved-login storage and the Start opening handler.
- Updated updater asset recognition and release packaging for v81.

Windows and macOS packages are built by the v81 release workflow.

---

### release notes v82

#### Triangulet Plus v82

- Test relogin now explicitly clicks and focuses the username field, clears and types the saved username, then clicks and types the saved password.
- Dispatches input/change events after setting each field so the website login form can process the entered values.
- Clicks the visible Login/Log in/Sign in submit button after both fields are filled, with a form-submit fallback.
- Keeps the 1-second form-render delay and short pauses between username, password, and submit actions.
- Preserves the running state during automatic token renewal and resumes the opener after the refreshed website token is available.
- The manual Test relogin also resumes opening if it was running before the test.
- Adds regression checks for the explicit field clicks, typing sequence, and submit click.
- Updates updater asset recognition and release packaging to v82.

---

### release notes v83

#### v83

- Fixed Open website so the embedded website window is revealed immediately and navigation is retried while the browser bridge initializes.
- Fixed automatic session renewal to navigate directly to the real `/login` page instead of relying on a delayed redirect from `/logout`.
- Changed the desktop app UI and input controls to the bundled Titan One font.
- Retained the five built-in themes, updater, saved-login flow, and opener resume behavior.

---

### release notes v84

#### v84

- Fixed the website window repeatedly stealing foreground focus. It is brought forward once when Open website is clicked, then browser readiness checks run without activating the window.
- Fixed automatic sign-in when the username field causes the login form to re-render: the password field is located again after username entry, focused, filled, and verified before submitting.
- Preserved the existing opener, automatic token renewal/resume, Titan One UI, and updater behavior.
- Fixed the Start opening wait loop as well: it no longer repeatedly brings the website window to the foreground while waiting for sign-in or opener readiness.

---

### release notes v85

#### v85

- Fixed the embedded website window stealing focus: background startup and readiness checks no longer activate it. Only the explicit Open website action reveals the browser.
- Fixed the Open website action when the browser process is still starting by waiting for its window handle before revealing it.
- Improved password autofill completion by dispatching the final change event and blurring the live password field before submitting.
- Preserved automatic token renewal and resuming opening after renewal, Titan One styling, and the existing updater behavior.

---

### release notes v86

#### v86

- Fixed Windows self-updates to download and run the versioned Setup installer after the app exits cleanly. Setup replaces the installed app, preserves user settings, and launches the new version.
- Added clearer updater handoff error logging so a failed installer launch does not silently leave the old version running.
- Added a periodic website-opener status heartbeat so the desktop Start/Stop button stays synchronized with the website opener.
- Expire stale opener status when the website window stops reporting, preventing the desktop panel from remaining stuck on Stop.
- Preserved the website opener, automatic session renewal, Titan One styling, and existing app data.

---

### release notes v87

#### Triangulet Plus v87

- Fixed automatic opener resumption after a successful website session renewal. The opener preserves its running heartbeat until the login redirect, allowing the desktop bridge to retain the resume intent.
- Fixed the desktop dashboard repaint after minimizing and restoring the window so text and UI are redrawn.
- Preserved existing opener, website sign-in, themes, and updater behavior.

---

### release notes v88

#### Triangulet Plus v88

- Fixed the relogin resume race: the new login document no longer reports a false stopped heartbeat before the bridge records that the previous opener was running.
- After the website session is restored, the app reselects the dashboard capsule and sends the Start command to the website opener's actual Start control.
- Added a regression test to prevent the login-navigation heartbeat race from returning.
- Preserved existing sign-in, updater, themes, dashboard, and user data.

---

### release notes v89

#### Triangulet Plus v89

##### Fixes
- Fixed saved-credential autofill after website login redirects by setting the WebView page nonce at the time the verified Triangulet page is evaluated, not only during document initialization.
- Added a regression test covering credential nonce availability on the login page.
- Retained the v88 session-resume and Start retry behavior for automatic relogin.

##### Verification
- Windows CI runs the website bridge, login, opener, and updater regression tests and builds the portable executable and installer.
- macOS CI compiles the app and runs updater asset tests.
- Live website sign-in, interactive Start clicks, and code signing must be verified separately; CI cannot simulate the real website or Windows GUI.

---

### release notes v90

#### Triangulet Plus v90

##### Fixes
- After automatic sign-in restores a website token, the embedded website now returns to `/stats`, where the Triangulet Plus opener UI is mounted.
- The renewal handoff is preserved across that redirect.
- When the opener UI loads, its saved running intent triggers the website's actual Start button; the native bridge continues retrying until a live running heartbeat is reported.
- Added a regression test for the post-login `/stats` redirect.

##### Verification
- Windows CI runs the browser bridge, login, opener, and updater regression tests and builds the portable executable and installer.
- macOS CI compiles the app and runs updater asset tests.
- Live website renewal, actual UI clicks, updater execution, and code signing are not independently verified by CI.

---

### release notes v91

#### Triangulet Plus v91

##### Fixed
- Fixed dashboard Start requests being acknowledged before the website opener actually entered its running state.
- Start requests remain queued until a capsule is selected and the opener controls are ready.
- The opener updates its actual running state directly instead of relying on a synthetic DOM button click.
- The dashboard waits for the website's live running heartbeat before reporting Start as successful, preventing false running/idle desynchronization.
- Fixed intermittent blank native UI labels after minimizing, restoring, or resizing the app. Labels are now drawn onto the live window during each paint instead of relying on a cached bitmap surface.

##### Verification
- JavaScript syntax and website bridge/opener regression tests.
- Windows x64 executable and installer build.
- macOS Intel and Apple Silicon builds and updater asset tests.

---

### release notes v92

#### Triangulet Plus v92

##### Fixes
- Stop the native dashboard from continuously repainting at 30 FPS solely because the opener is running. The running state no longer forces perpetual animation; the UI redraws for actual transitions and data changes, reducing whole-window flicker.
- Route dashboard Start/Stop requests through the website opener's real Start and Stop button click handlers. Keep requests pending until the capsule and controls are ready, and only confirm the requested state after the website reports it.
- Keep repeated Stop requests idempotent so a stale dashboard command does not produce duplicate transitions.

##### Verification
- Windows build and bridge/opener regression tests run in GitHub Actions.
- macOS build and updater asset tests run in GitHub Actions.
- Live website Start click-through, updater execution, and automatic code signing require separate runtime verification.

---

### release notes v93

#### Triangulet Plus v93

##### Start/Stop reliability
- Native Start and Stop commands now wait for a fresh website status heartbeat confirming the requested state. A queued bridge request is no longer treated as success.
- The opener serializes status reports and drops stale queued reports when a newer Start/Stop command changes the state.
- Dashboard commands use the same authoritative opener state transition as the website controls, without relying on synthetic DOM clicks.
- Stop aborts an in-flight browser request where possible and prevents further loop iterations from starting.

##### UI flicker
- Removed continuous full-window animation while the opener is running. The dashboard redraws for actual transitions and data changes rather than pulsing indefinitely.

##### Verification
- Windows JavaScript syntax, bridge/opener tests, and executable/installer builds run in GitHub Actions.
- macOS compile, updater asset tests, and Intel/Apple Silicon builds run in GitHub Actions.
- Live website Start/Stop click-through, updater execution, and automatic code signing require separate runtime verification.

---

### release notes v94

#### Triangulet Plus v94

- Automatic website session renewal now waits one second before navigating through the site's logout page.
- The logout-to-login redirect waits one second.
- Saved credentials are entered with one-second pauses between username, password, and the real sign-in button.
- After a successful sign-in returns to `/stats`, the opener waits one second for the page and controls to settle, then resumes if it was running before renewal.
- Preserves the existing opener, dashboard, themes, updater, and release assets.
- Cloudflare verification remains manual.

---

### release notes v95

#### Triangulet Plus v95

- Fixed session-renewal resume so the website opener Start command is sent immediately when the renewed `tokenraw` session is detected.
- The app no longer waits for dashboard capsule and inventory refreshes before requesting Start.
- If no capsule is configured, the website opener can select the first available capsule itself.
- Dashboard capsule/inventory refresh now runs after the website opener reports that it is opening.
- Added a regression test ensuring opener resume is requested before dashboard refresh.
- Preserves existing features, themes, and updater/release packaging.
- Cloudflare verification remains manual.

---

### release notes v96

#### Triangulet Plus v96

- Fixed pack opener auto-resume during both manual/session-error relogins and the app's scheduled token renewal.
- The opener now persists its running intent in same-origin sessionStorage during its active heartbeat so the login renewal flow can restore the Start state reliably.
- Explicitly stopping the opener clears the saved resume intent to prevent unwanted auto-start after a user stop.
- Added a regression test for persistence and clearing of the resume marker.
- Keeps the v95 immediate Start-before-dashboard-refresh behavior and existing app features.
- Cloudflare verification remains manual; automatic code signing is not configured in the release workflow.

---

### release notes v97

#### Triangulet Plus v97

- Fixed pack opener auto-resume during both manual/session-error relogins and the app's scheduled token renewal.
- The opener now persists its running intent in same-origin sessionStorage during its active heartbeat so the login renewal flow can restore the Start state reliably.
- Explicitly stopping the opener clears the saved resume intent to prevent unwanted auto-start after a user stop.
- Added a regression test for persistence and clearing of the resume marker.
- Keeps the v95 immediate Start-before-dashboard-refresh behavior and existing app features.
- Added a previous-version picker listing published releases with a compatible installer for this operating system.
- Older releases install through the existing updater checksum, executable validation, installer handoff and restart flow.
- Automatic updating is turned off when downgrading, so the app does not immediately upgrade itself back after restart; it can be re-enabled in Settings.
- Retains the v97 opener performance improvements and existing app features.
- Cloudflare verification remains manual; automatic code signing is not configured in the release workflow.

---

### release notes v98

#### Triangulet Plus v98

##### Fixed
- Fixed the website opener freezing the whole website window as soon as it loaded. v97's loop skipped its timer when the delay was under 1 ms (the default is 0.01 ms), so while the opener was idle it spun forever and nothing after it, including Start, Stop and the dashboard bridge, ever ran. The loop now always gives the browser a turn: it polls every 50 ms while stopped and never spins when no request was sent.
- Saved custom themes can be selected again. v78's five-theme list reset every custom theme to dark; unknown names still fall back to dark.
- The previous-version list now reads every page of releases from GitHub, so versions beyond the newest 100 still appear.

##### Tests
- Added a test that runs the opener loop in Node and fails if the page's event loop is ever starved.
- Added a test for the multi-page release list.
- Updated tests that still described behavior changed on purpose in v60, v67 and v78 (settings version, Chroma/Mystical-only log, white instead of light theme). The paste-token test no longer touches the real site.

Cloudflare verification remains manual; automatic code signing is not configured in the release workflow.

---

## appendix b: .github/workflows/release.yml

````yaml
name: Build and publish Triangulet Plus

# One workflow for every version. Merge or push to main with a new appVersion in src/scene.go
# and a docs/release-notes-vNN.md, and this builds and publishes release vNN by itself.
# If release vNN already exists it does nothing, so later pushes never overwrite a release.

on:
  push:
    branches: [main]
    paths:
      - "src/**"
      - "docs/release-notes-v*.md"
      - ".github/workflows/release.yml"
  workflow_dispatch:
    inputs:
      force:
        description: "build and publish even if this version's release already exists"
        type: boolean
        default: false

permissions:
  contents: write

concurrency:
  group: triangulet-release
  cancel-in-progress: false

jobs:
  version:
    runs-on: ubuntu-latest
    outputs:
      ver: ${{ steps.v.outputs.ver }}
      skip: ${{ steps.v.outputs.skip }}
    steps:
      - name: Checkout
        uses: actions/checkout@v4
      - name: Read the version and check for an existing release
        id: v
        env:
          GH_TOKEN: ${{ github.token }}
          FORCE: ${{ inputs.force }}
        run: |
          VER=$(grep -oP 'appVersion = "\K[0-9]+' src/scene.go)
          test -n "$VER" || { echo "could not read appVersion from src/scene.go"; exit 1; }
          if [ ! -f "docs/release-notes-v$VER.md" ]; then
            echo "missing docs/release-notes-v$VER.md: add the release notes for v$VER first"; exit 1
          fi
          SKIP=false
          if [ "$FORCE" != "true" ] && gh api "repos/${{ github.repository }}/releases/tags/v$VER" >/dev/null 2>&1; then
            SKIP=true
            echo "release v$VER already exists: nothing to do"
          fi
          echo "ver=$VER" >> "$GITHUB_OUTPUT"
          echo "skip=$SKIP" >> "$GITHUB_OUTPUT"

  windows-x64:
    needs: version
    if: needs.version.outputs.skip != 'true'
    runs-on: windows-latest
    steps:
      - name: Checkout
        uses: actions/checkout@v4
      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: "1.22.x"
      - name: Set up Python
        uses: actions/setup-python@v5
        with:
          python-version: "3.x"
      - name: Install icon generator dependency
        run: python -m pip install --upgrade pillow
      - name: Download licensed Titan One font for embedding
        shell: pwsh
        run: |
          New-Item -ItemType Directory -Force src/assets | Out-Null
          Invoke-WebRequest -Uri "https://raw.githubusercontent.com/google/fonts/main/ofl/titanone/TitanOne-Regular.ttf" -OutFile src/assets/TitanOne.ttf
          if ((Get-Item src/assets/TitanOne.ttf).Length -lt 20000) { throw "Titan One font download was incomplete" }
      - name: Generate Windows icon and version resources
        working-directory: src
        run: python tools/genres.py ${{ needs.version.outputs.ver }}
      - name: Resolve Go module dependencies
        working-directory: src
        run: go mod tidy
      - name: Check embedded opener JavaScript
        run: node --check src/CapsuleOpener_MENU.js
      - name: Run website bridge and opener tests
        working-directory: src
        timeout-minutes: 2
        run: go test -run 'Test(InstallerUpdateHelperWaitsForAppThenRunsSetup|PerformanceGuideCopyContent|BuiltInThemesAreExactlyFive|Browser|Webhook|UpdateNotesFormatting|Credential|Credentials|WebsiteOpenerDelayConfig|WebsiteOpenerApplies|Discord|SaveWebsite|PublishedReleaseAssetMatchesUpdater|AllowedUpdateHost|ListPreviousReleases|InstallSelectedReleaseDisablesAutoUpdate|WindowsUpdateHelper|QuoteWindowsArg)' ./...
      - name: Build portable Windows x64 executable
        working-directory: src
        shell: pwsh
        run: |
          New-Item -ItemType Directory -Force ../dist | Out-Null
          $env:GOOS = "windows"
          $env:GOARCH = "amd64"
          $env:CGO_ENABLED = "0"
          go build -trimpath -ldflags="-s -w -H=windowsgui" -o ../dist/TrianguletPlus-v${{ needs.version.outputs.ver }}.exe .
      - name: Build versioned installer and portable alias
        working-directory: src
        shell: pwsh
        run: |
          Copy-Item ../dist/TrianguletPlus-v${{ needs.version.outputs.ver }}.exe installer/TrianguletOpener.exe -Force
          Push-Location installer
          go build -trimpath -ldflags="-s -w -H=windowsgui -X main.version=${{ needs.version.outputs.ver }}" -o ../../dist/TrianguletPlus-Setup-v${{ needs.version.outputs.ver }}.exe .
          Pop-Location
          Copy-Item ../dist/TrianguletPlus-v${{ needs.version.outputs.ver }}.exe ../dist/TrianguletOpener-v${{ needs.version.outputs.ver }}.exe -Force
      - name: Package Windows release ZIP
        shell: pwsh
        run: |
          Copy-Item docs/release-notes-v${{ needs.version.outputs.ver }}.md dist/release-notes-v${{ needs.version.outputs.ver }}.md
          Compress-Archive -Path dist/TrianguletPlus-v${{ needs.version.outputs.ver }}.exe,dist/TrianguletPlus-Setup-v${{ needs.version.outputs.ver }}.exe,dist/release-notes-v${{ needs.version.outputs.ver }}.md -DestinationPath dist/TrianguletPlus-Windows-v${{ needs.version.outputs.ver }}.zip -Force
      - name: Upload Windows release assets
        uses: actions/upload-artifact@v4
        with:
          name: windows-release
          path: |
            dist/TrianguletPlus-v${{ needs.version.outputs.ver }}.exe
            dist/TrianguletPlus-Setup-v${{ needs.version.outputs.ver }}.exe
            dist/TrianguletOpener-v${{ needs.version.outputs.ver }}.exe
            dist/TrianguletPlus-Windows-v${{ needs.version.outputs.ver }}.zip
          if-no-files-found: error

  macos:
    needs: version
    if: needs.version.outputs.skip != 'true'
    runs-on: ubuntu-latest
    steps:
      - name: Checkout
        uses: actions/checkout@v4
      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: "1.26.x"
      - name: Resolve Go module dependencies
        working-directory: src
        run: go mod tidy
      - name: Compile Go test packages (skip legacy integration tests)
        working-directory: src
        timeout-minutes: 4
        run: go test -run '^$' ./...
      - name: Run updater asset tests
        working-directory: src
        timeout-minutes: 2
        run: go test -run 'Test(PublishedReleaseAssetMatchesUpdater|AllowedUpdateHost)' ./...
      - name: Build Intel and Apple Silicon app bundles and updater binaries
        working-directory: src
        shell: bash
        run: |
          set -euo pipefail
          mkdir -p ../dist/mac
          for arch in amd64 arm64; do
            if [ "$arch" = "amd64" ]; then label="Intel"; else label="Apple Silicon"; fi
            app="../dist/mac/Triangulet Plus ($label).app"
            mkdir -p "$app/Contents/MacOS" "$app/Contents/Resources"
            binary="../dist/TrianguletPlus-mac-$arch-v${{ needs.version.outputs.ver }}"
            GOOS=darwin GOARCH="$arch" CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$binary" .
            cp "$binary" "$app/Contents/MacOS/TrianguletPlus"
            chmod +x "$app/Contents/MacOS/TrianguletPlus"
            cat > "$app/Contents/Info.plist" <<PLIST
          <?xml version="1.0" encoding="UTF-8"?>
          <!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
          <plist version="1.0"><dict>
            <key>CFBundleName</key><string>Triangulet Plus</string>
            <key>CFBundleDisplayName</key><string>Triangulet Plus</string>
            <key>CFBundleIdentifier</key><string>xyz.triangulet.plus</string>
            <key>CFBundleExecutable</key><string>TrianguletPlus</string>
            <key>CFBundlePackageType</key><string>APPL</string>
            <key>CFBundleShortVersionString</key><string>${{ needs.version.outputs.ver }}</string>
            <key>CFBundleVersion</key><string>${{ needs.version.outputs.ver }}</string>
            <key>LSMinimumSystemVersion</key><string>10.15</string>
          </dict></plist>
          PLIST
          done
          cat > ../dist/mac/install.command <<'INSTALL'
          #!/bin/bash
          set -e
          DIR="$(cd "$(dirname "$0")" && pwd)"
          case "$(uname -m)" in
            arm64) APP="$DIR/Triangulet Plus (Apple Silicon).app" ;;
            x86_64) APP="$DIR/Triangulet Plus (Intel).app" ;;
            *) echo "Unsupported Mac architecture: $(uname -m)"; exit 1 ;;
          esac
          DEST="/Applications/Triangulet Plus.app"
          if [ -w /Applications ]; then
            rm -rf "$DEST"
            cp -R "$APP" "$DEST"
          else
            sudo rm -rf "$DEST"
            sudo cp -R "$APP" "$DEST"
          fi
          echo "Installed to $DEST"
          open "$DEST"
          INSTALL
          chmod +x ../dist/mac/install.command
          cat > ../dist/mac/README-mac.txt <<'README'
          triangulet plus v${{ needs.version.outputs.ver }} for mac

          1. unzip this package.
          2. run install.command to copy the app into /Applications.
          3. if macos blocks the unsigned app, control-click the app in Applications,
             choose open, then confirm.

          this mac build uses the existing dashboard and opens it in your default
          browser. the embedded website opener is windows-only in v${{ needs.version.outputs.ver }}.

          included app bundles:
          - Triangulet Plus (Intel).app: intel macs (x86_64)
          - Triangulet Plus (Apple Silicon).app: apple silicon macs (arm64)
          README
          cd ../dist/mac
          zip -qr ../../dist/TrianguletPlus-mac-v${{ needs.version.outputs.ver }}.zip .
      - name: Upload macOS release package
        uses: actions/upload-artifact@v4
        with:
          name: macos-release
          path: |
            dist/TrianguletPlus-mac-v${{ needs.version.outputs.ver }}.zip
            dist/TrianguletPlus-mac-amd64-v${{ needs.version.outputs.ver }}
            dist/TrianguletPlus-mac-arm64-v${{ needs.version.outputs.ver }}
          if-no-files-found: error

  publish:
    if: needs.version.outputs.skip != 'true'
    runs-on: ubuntu-latest
    needs: [version, windows-x64, macos]
    steps:
      - name: Checkout
        uses: actions/checkout@v4
      - name: Download Windows assets
        uses: actions/download-artifact@v4
        with:
          name: windows-release
          path: dist
      - name: Download macOS asset
        uses: actions/download-artifact@v4
        with:
          name: macos-release
          path: dist
      - name: Publish GitHub release v${{ needs.version.outputs.ver }}
        uses: softprops/action-gh-release@v2
        with:
          tag_name: v${{ needs.version.outputs.ver }}
          name: v${{ needs.version.outputs.ver }}
          body_path: docs/release-notes-v${{ needs.version.outputs.ver }}.md
          draft: false
          prerelease: false
          fail_on_unmatched_files: true
          overwrite_files: true
          files: |
            dist/TrianguletPlus-v${{ needs.version.outputs.ver }}.exe
            dist/TrianguletPlus-Setup-v${{ needs.version.outputs.ver }}.exe
            dist/TrianguletOpener-v${{ needs.version.outputs.ver }}.exe
            dist/TrianguletPlus-Windows-v${{ needs.version.outputs.ver }}.zip
            dist/TrianguletPlus-mac-v${{ needs.version.outputs.ver }}.zip
            dist/TrianguletPlus-mac-amd64-v${{ needs.version.outputs.ver }}
            dist/TrianguletPlus-mac-arm64-v${{ needs.version.outputs.ver }}
````

## appendix c: src/CapsuleOpener_MENU.js (v98)

````js
(async function TrianguletOpener() {
    // === CONFIG ===
    let openDelayMs = 0.01;
    const API_PACKS = '/data/trians';
    const API_OPEN = '/api/open';
    const SESSION_RENEWAL_MESSAGES = [
        'cannot open more', "can't open more", 'cannot open any more', "can't open any more",
        'no more capsules', 'no more opens', 'open limit reached', 'opening limit reached',
        'maximum opens reached', 'session expired', 'session has expired', 're-login',
        'relogin', 'logout and login', 'log out and log in', 'please logout', 'login again'
    ];

    // Read the current website token for every request. Triangulet stores it
    // in the tokenraw cookie, and some page versions also expose triangulet.tokenraw.
    // Prefer the cookie so a refreshed website token is picked up immediately.
    function currentSiteToken() {
        try {
            const prefix = 'tokenraw=';
            const cookie = document.cookie.split(';').map(part => part.trim()).find(part => part.startsWith(prefix));
            if (cookie) {
                const raw = cookie.slice(prefix.length);
                if (raw) {
                    try { return decodeURIComponent(raw).trim(); }
                    catch (_) { return raw.trim(); }
                }
            }
        } catch (_) {}

        try {
            const site = window.triangulet || (typeof triangulet !== 'undefined' ? triangulet : null);
            const token = site && site.tokenraw;
            return token ? String(token).trim() : null;
        } catch (_) {
            return null;
        }
    }

    if (!currentSiteToken()) {
        console.error('triangulet.tokenraw not found. Aborting.');
        alert('triangulet.tokenraw not found. Make sure you are signed in to Triangulet in this window.');
        return;
    }

    // The dashboard can update the website opener's live loop delay.
    window.__triPlusSetDelay = function(ms) {
        const value = Number(ms);
        if (!Number.isFinite(value) || value < 0 || value > 60000) return false;
        openDelayMs = value;
        return true;
    };

    // === STATE ===
    const rarities = ['Uncommon', 'Rare', 'Epic', 'Legendary', 'Chroma', 'Mystical'];
    const unlocks = rarities.reduce((acc, r) => (acc[r] = {}, acc), {});
    let unique = 'NONE';
    let opened = 0;
    let running = false;
    let inFlight = false;
    let activeOpenController = null;
    // Preserve the opener's prior running state across the website's logout/login renewal.
    let resumeAfterRenewal = false;
    try { resumeAfterRenewal = sessionStorage.getItem('triPlusResumeOpeningAfterLogin') === '1'; } catch (_) {}
    let renewalPending = false;
    let selectedPack = null;
    let appRequestedRunning = null;
    if (resumeAfterRenewal) appRequestedRunning = true;
    let appControlsReady = false;
    let minimized = false;

    // === CREATE UI ===
    const box = document.createElement('div');
    Object.assign(box.style, {
        position: 'fixed', top: '10px', right: '10px', width: '260px', padding: '10px',
        background: '#1e1e1e', color: '#eee', border: '2px solid #444', borderRadius: '12px',
        zIndex: '2147483647', display: 'flex', flexDirection: 'column',
        boxShadow: '0 6px 18px rgba(0,0,0,0.8)', fontFamily: 'Titan One,sans-serif',
        transition: 'width 0.2s, height 0.2s', resize: 'both', overflow: 'auto',
        maxWidth: '400px', maxHeight: '600px'
    });
    document.body.appendChild(box);
    window.__triPlusOpenerUI = box;

    // Header container
    const headerContainer = document.createElement('div');
    headerContainer.style.display = 'flex';
    headerContainer.style.justifyContent = 'space-between';
    headerContainer.style.alignItems = 'center';
    box.appendChild(headerContainer);

    const header = document.createElement('h4');
    header.textContent = 'Triangulet Plus Opener';
    header.style.margin = '0';
    header.style.flex = '1';
    header.style.fontSize = '14px';
    header.style.userSelect = 'none';
    headerContainer.appendChild(header);

    const buttonsContainer = document.createElement('div');
    buttonsContainer.style.display = 'flex';
    buttonsContainer.style.gap = '4px';
    headerContainer.appendChild(buttonsContainer);

    const minimizeBtn = document.createElement('button');
    minimizeBtn.textContent = '–';
    Object.assign(minimizeBtn.style, {
        cursor: 'pointer', fontWeight: 'bold', fontSize: '16px',
        border: 'none', background: 'transparent', color: '#eee'
    });
    buttonsContainer.appendChild(minimizeBtn);

    const closeBtn = document.createElement('button');
    closeBtn.textContent = '×';
    Object.assign(closeBtn.style, {
        cursor: 'pointer', fontWeight: 'bold', fontSize: '16px',
        border: 'none', background: 'transparent', color: '#f33'
    });
    buttonsContainer.appendChild(closeBtn);

    const content = document.createElement('div');
    content.style.display = 'flex';
    content.style.flexDirection = 'column';
    content.style.gap = '6px';
    box.appendChild(content);

    // Pack select
    const packSelect = document.createElement('select');
    Object.assign(packSelect.style, {
        width: '100%', padding: '6px', marginBottom: '6px', background: '#333', color: '#eee', border: '1px solid #555', borderRadius: '6px'
    });
    packSelect.disabled = true;
    content.appendChild(packSelect);

    // The app dashboard owns capsule selection. If its choice arrives before the
    // website finishes loading the capsule list, keep it and apply it afterward.
    let appRequestedPack = null;
    function applyAppCapsule(name) {
        const wanted = String(name || '').trim();
        if (!wanted) return false;
        appRequestedPack = wanted;
        const option = Array.from(packSelect.options).find(o => o.value.toLowerCase() === wanted.toLowerCase());
        if (!option) {
            if (packSelect.disabled || packSelect.options.length <= 1) return true;
            if (typeof addLogLine === 'function') addLogLine('Capsule not found: ' + wanted, 'error');
            appRequestedPack = null;
            return false;
        }
        appRequestedPack = null;
        if (packSelect.value !== option.value) {
            packSelect.value = option.value;
            packSelect.dispatchEvent(new Event('change', { bubbles: true }));
        } else {
            selectedPack = option.value;
        }
        return true;
    }
    window.__triPlusSetCapsule = applyAppCapsule;
    if (typeof window.__triPlusPendingCapsule === 'string') {
        appRequestedPack = window.__triPlusPendingCapsule;
        window.__triPlusPendingCapsule = undefined;
    }

    // Accept a dashboard start/stop request even while the rest of this script
    // is still waiting for the website's capsule list.
    window.__triPlusSetRunning = function(on) {
        appRequestedRunning = !!on;
        return true;
    };
    if (typeof window.__triPlusPendingRunning === 'boolean') {
        appRequestedRunning = window.__triPlusPendingRunning;
        window.__triPlusPendingRunning = undefined;
    }
    // Renewal intent wins over a stale stopped status reported during logout.
    if (resumeAfterRenewal) appRequestedRunning = true;

    // Buttons
    const controls = document.createElement('div');
    controls.style.display = 'flex';
    controls.style.gap = '6px';
    content.appendChild(controls);

    const startBtn = document.createElement('button');
    startBtn.textContent = 'Start';
    Object.assign(startBtn.style, {
        flex: '1', padding: '6px', background: '#039162', color: 'white', border: 'none',
        borderRadius: '6px', cursor: 'pointer', boxShadow: '0 4px 0 #01744e'
    });
    startBtn.disabled = true;
    controls.appendChild(startBtn);

    const stopBtn = document.createElement('button');
    stopBtn.textContent = 'Stop';
    Object.assign(stopBtn.style, {
        flex: '1', padding: '6px', background: '#b30000', color: 'white', border: 'none',
        borderRadius: '6px', cursor: 'pointer', boxShadow: '0 4px 0 #760000'
    });
    stopBtn.disabled = true;
    controls.appendChild(stopBtn);

    // Info text
    const recent = document.createElement('p');
    recent.textContent = `RECENT UNIQUE: ${unique}`;
    recent.style.margin = '4px 0';
    content.appendChild(recent);

    const openedEl = document.createElement('p');
    openedEl.textContent = `CAPSULES OPENED: ${opened.toLocaleString()}`;
    openedEl.style.margin = '4px 0';
    content.appendChild(openedEl);

    // Logs
    const logs = document.createElement('div');
    Object.assign(logs.style, {
        maxHeight: '140px', overflow: 'auto', background: '#222', padding: '6px',
        borderRadius: '6px', fontSize: '12px', color: '#eee'
    });
    logs.textContent = 'No actions yet.';
    content.appendChild(logs);

    const counts = document.createElement('div');
    counts.style.marginTop = '6px';
    content.appendChild(counts);

    // BUTTONS
    minimizeBtn.addEventListener('click', () => {
        minimized = !minimized;
        content.style.display = minimized ? 'none' : 'flex';
        box.style.width = minimized ? '140px' : '260px';
    });

    closeBtn.addEventListener('click', () => {
        running = false;
        try { sessionStorage.removeItem('triPlusResumeOpeningAfterLogin'); } catch (_) {}
        if (activeOpenController) {
            try { activeOpenController.abort(); } catch (_) {}
            activeOpenController = null;
        }
        resumeAfterRenewal = false;
        try { sessionStorage.removeItem('triPlusResumeOpeningAfterLogin'); } catch (_) {}
        reportOpenerStatus(false);
        box.remove();
    });

    // Keep the log bounded. An endlessly growing DOM was slowing long AFK sessions.
    const MAX_LOG_LINES = 100;
    function addLogLine(text, type = 'info') {
        const el = document.createElement('div');
        el.textContent = text;
        if (type === 'error') el.style.color = '#f55';
        logs.appendChild(el);
        while (logs.childElementCount > MAX_LOG_LINES) logs.firstElementChild.remove();
        logs.scrollTop = logs.scrollHeight;
    }

    let statusReportQueue = Promise.resolve();
    function reportOpenerStatus(on) {
        const desired = !!on;
        statusReportQueue = statusReportQueue.then(() => {
            // Drop an older queued status if a newer Start/Stop changed state.
            if (desired !== running) return;
            if (typeof window.bridgeOpenerStatus !== 'function') return;
            return window.bridgeOpenerStatus(desired);
        }).catch(err => {
            console.warn('Could not report opener status to Triangulet Plus', err);
        });
        return statusReportQueue;
    }

    // Persist the actual running intent alongside the dashboard heartbeat. The native
    // scheduled logout/login renewal runs from a separate injection and otherwise
    // cannot reliably know whether the opener was active in a background WebView.
    // This marker is removed on Stop and restored automatically on the renewed /stats.
    window.setInterval(() => {
        try {
            if (running) sessionStorage.setItem('triPlusResumeOpeningAfterLogin', '1');
            else sessionStorage.removeItem('triPlusResumeOpeningAfterLogin');
        } catch (_) {}
        reportOpenerStatus(running);
    }, 1000);

    function isSessionRenewalResponse(status, body) {
        if (status !== 400) return false;
        const message = String(body || '').toLowerCase();
        return SESSION_RENEWAL_MESSAGES.some(phrase => message.includes(phrase));
    }

    function beginSessionRenewal() {
        if (renewalPending) return;
        renewalPending = true;
        try {
            if (running) sessionStorage.setItem('triPlusResumeOpeningAfterLogin', '1');
            sessionStorage.setItem('triPlusRenewalPending', '1');
            sessionStorage.setItem('triPlusRenewalSawLogin', '0');
            sessionStorage.setItem('triPlusRenewAt', '0');
        } catch (_) {}
        // Keep reporting the previous running state until the browser navigates.
        // The native bridge observes the session-ended event and records that it
        // must resume after login. Reporting false here races that event and loses
        // the resume request.
        startBtn.disabled = true;
        stopBtn.disabled = true;
        addLogLine('The site requested a session reset. Opening /login…', 'error');
        console.warn('Triangulet requested a website session reset; navigating to /login.');
        window.setTimeout(() => window.location.assign('/logout'), 1000);
    }

    function isCloudflareChallengeResponse(response, body) {
        if (response.status !== 403 && response.status !== 503) return false;
        if (String(response.headers.get('cf-mitigated') || '').toLowerCase() === 'challenge') return true;
        const text = String(body || '').toLowerCase();
        return ['just a moment', 'challenge-platform', 'cf-chl', 'cf-challenge',
            'verify you are human', 'checking your browser', 'enable javascript and cookies']
            .some(marker => text.includes(marker));
    }

    async function websiteRequest(url, options = {}) {
        const token = currentSiteToken();
        if (!token) {
            beginSessionRenewal();
            throw new Error('No active Triangulet website session. Automatic sign-in is starting.');
        }

        const headers = new Headers(options.headers || {});
        headers.set('authorization', token);
        const response = await fetch(url, {
            ...options,
            headers,
            credentials: 'include'
        });

        if (response.status === 400 || response.status === 401 || response.status === 403) {
            const body = await response.clone().text();
            const challenge = isCloudflareChallengeResponse(response, body);
            const expiredMessage = response.status === 400 && isSessionRenewalResponse(response.status, body);
            const rejectedToken = response.status === 401 || response.status === 403;
            if (!challenge && (expiredMessage || rejectedToken)) beginSessionRenewal();
        }
        return response;
    }

    packSelect.addEventListener('change', () => {
        selectedPack = packSelect.value || null;
        addLogLine(selectedPack ? ('Selected pack: ' + selectedPack) : 'Pack cleared.');
        if (selectedPack) applyAppRunningRequest();
    });

    // FETCH PACKS
    try {
        const res = await websiteRequest(API_PACKS, { headers: { Accept: 'application/json', 'Content-Type': 'application/json' } });
        if (!res.ok) throw new Error(`Failed to fetch packs: ${res.status}`);
        const data = await res.json();
        packSelect.innerHTML = '';
        const placeholder = document.createElement('option');
        placeholder.value = '';
        placeholder.textContent = 'Select a capsule...';
        packSelect.appendChild(placeholder);

        data.ValuesnCapsules.forEach(p => {
            const opt = document.createElement('option');
            opt.value = p.name;
            opt.textContent = p.name;
            packSelect.appendChild(opt);
        });

        if (appRequestedPack) {
            const requested = appRequestedPack;
            if (!applyAppCapsule(requested) && data.ValuesnCapsules.length > 0) {
                addLogLine('Dashboard capsule not found; using the first available capsule.', 'error');
                packSelect.value = data.ValuesnCapsules[0].name;
                packSelect.dispatchEvent(new Event('change', { bubbles: true }));
            }
        } else if (appRequestedRunning === true && data.ValuesnCapsules.length > 0) {
            // Start from the app should still work on a fresh config with no
            // saved capsule: select the first real capsule instead of staying
            // stuck on the placeholder option.
            packSelect.value = data.ValuesnCapsules[0].name;
            packSelect.dispatchEvent(new Event('change', { bubbles: true }));
        }
        packSelect.disabled = false;
        startBtn.disabled = false;
        stopBtn.disabled = true;
        addLogLine('Packs loaded.');
    } catch (err) {
        packSelect.innerHTML = '<option value="">Failed to load packs</option>';
        addLogLine('Error loading packs: ' + err.message, 'error');
        console.error(err);
        return;
    }



    // Coalesce rarity-list repainting: each successful pull updates the counters,
    // but rebuilding the entire rarity DOM for every request costs throughput.
    let countsRenderPending = false;
    function renderCounts() {
        if (countsRenderPending) return;
        countsRenderPending = true;
        window.setTimeout(() => {
            countsRenderPending = false;
            counts.innerHTML = '';
            rarities.forEach(r => {
                const title = document.createElement('div');
                title.style.fontWeight = '700';
                title.style.marginTop = '4px';
                title.textContent = r;
                counts.appendChild(title);
                const items = unlocks[r];
                if (!items || Object.keys(items).length === 0) {
                    const none = document.createElement('div');
                    none.textContent = '—';
                    none.style.fontSize = '12px';
                    counts.appendChild(none);
                } else {
                    Object.keys(items).forEach(k => {
                        const line = document.createElement('div');
                        line.textContent = `${k}: ${items[k].toLocaleString()}x`;
                        line.style.fontSize = '12px';
                        counts.appendChild(line);
                    });
                }
            });
        }, 200);
    }

    async function doOpen() {
        if (!selectedPack) return addLogLine('No pack selected.', 'error');
        if (inFlight) return;
        inFlight = true;
        const controller = new AbortController();
        activeOpenController = controller;
        try {
            const res = await websiteRequest(API_OPEN, {
                method: 'POST',
                headers: { Accept: 'application/json', 'Content-Type': 'application/json' },
                body: JSON.stringify({ capsule: selectedPack }),
                signal: controller.signal
            });
            if (!res.ok) throw new Error('Open failed: ' + res.status);
            const response = await res.json();
            if (response?.rarity && response?.trian) {
                try {
                    const report = window.bridgeReportPull && window.bridgeReportPull(selectedPack, response.rarity, response.trian, !!response.new);
                    if (report && typeof report.catch === 'function') report.catch(console.error);
                } catch (reportError) {
                    console.warn('Could not sync this pull to the app dashboard', reportError);
                }
                if (response.new) unique = response.trian;
                unlocks[response.rarity][response.trian] = (unlocks[response.rarity][response.trian] || 0) + 1;
                opened++;
                recent.textContent = `RECENT UNIQUE: ${unique}`;
                openedEl.textContent = `CAPSULES OPENED: ${opened.toLocaleString()}`;
                addLogLine(`${response.rarity} ${response.trian} (${unlocks[response.rarity][response.trian]}x)`);
                renderCounts();
            } else {
                addLogLine('Unexpected response', 'error');
                console.log(response);
            }
        } catch (err) {
            if (err && err.name === 'AbortError') {
                // Stop cancels the outstanding browser request where possible.
            } else if (!renewalPending) {
                addLogLine('Open error: ' + err.message, 'error');
                console.error(err);
            }
        } finally {
            if (activeOpenController === controller) activeOpenController = null;
            inFlight = false;
        }
    }

    const sleepMs = ms => new Promise(resolve => setTimeout(resolve, ms));
    async function openLoop() {
        // Every pass must hand control back to the browser's event loop (a timer, not just a
        // resolved promise). A loop that only awaits already-finished work freezes the whole page,
        // including the code that starts the opener.
        while (true) {
            if (!running) {
                await sleepMs(50);
                continue;
            }
            const started = performance.now();
            await doOpen();
            if (openDelayMs >= 1) {
                await sleepMs(openDelayMs);
            } else if (performance.now() - started < 2) {
                // Nothing real was sent (for example no capsule is selected): never spin.
                await sleepMs(10);
            }
            // A sub-millisecond setting after a real request adds no timer: the fetch already yielded.
        }
    }
    openLoop();

    // Keep opener state independent of DOM button enabled state. This avoids
    // WebView automation silently losing a Start click during control mounting.
    function setOpenerRunning(wanted, source = 'dashboard') {
        if (wanted && !selectedPack) return false;
        if (wanted) {
            if (running) return true;
            running = true;
            resumeAfterRenewal = false;
            try { sessionStorage.removeItem('triPlusResumeOpeningAfterLogin'); } catch (_) {}
            reportOpenerStatus(true);
            startBtn.disabled = true;
            stopBtn.disabled = false;
            addLogLine(source === 'button' ? 'Opener started.' : 'Opener started from Triangulet Plus.');
            return true;
        }
        if (!running) {
            startBtn.disabled = false;
            stopBtn.disabled = true;
            reportOpenerStatus(false);
            return true;
        }
        running = false;
        if (activeOpenController) {
            try { activeOpenController.abort(); } catch (_) {}
            activeOpenController = null;
        }
        reportOpenerStatus(false);
        startBtn.disabled = false;
        stopBtn.disabled = true;
        addLogLine(source === 'button' ? 'Opener stopped.' : 'Opener stopped from Triangulet Plus.');
        return true;
    }

    startBtn.addEventListener('click', () => {
        appRequestedRunning = null;
        if (!setOpenerRunning(true, 'button')) addLogLine('Select a capsule first.', 'error');
    });

    stopBtn.addEventListener('click', () => {
        appRequestedRunning = null;
        setOpenerRunning(false, 'button');
    });

    // Keep dashboard requests pending until a capsule and the controls are ready.
    function applyAppRunningRequest() {
        if (!appControlsReady || appRequestedRunning === null) return false;
        const wanted = appRequestedRunning;
        if (wanted && !selectedPack) {
            if (packSelect.options.length > 1) {
                packSelect.selectedIndex = 1;
                packSelect.dispatchEvent(new Event('change', { bubbles: true }));
            }
            if (!selectedPack) return false;
        }
        if (!setOpenerRunning(wanted, 'dashboard')) return false;
        appRequestedRunning = null;
        return running === wanted;
    }
    window.__triPlusSetRunning = function(on) {
        appRequestedRunning = !!on;
        if (!appControlsReady) return false;
        const applied = applyAppRunningRequest();
        return applied && running === !!on;
    };
    appControlsReady = true;
    if (resumeAfterRenewal) {
        appRequestedRunning = true;
        addLogLine('Website session restored; resuming the opener that was running before renewal.');
    }
    if (appRequestedRunning !== null) {
        // Give the restored /stats page and opener controls one full second to settle
        // before resuming the previously running opener.
        window.setTimeout(() => applyAppRunningRequest(), 1000);
    }

    // === DRAG BOX ===
    (function drag(el) {
        let isDown = false, startX = 0, startY = 0, startLeft = 0, startTop = 0;
        el.style.cursor = 'move';
        header.addEventListener('mousedown', e => {
            if (['INPUT','SELECT','BUTTON'].includes(e.target.tagName)) return;
            isDown = true;
            startX = e.clientX; startY = e.clientY;
            startLeft = el.offsetLeft; startTop = el.offsetTop;
            document.body.style.userSelect = 'none';
        });
        document.addEventListener('mousemove', e => {
            if (!isDown) return;
            el.style.left = startLeft + (e.clientX - startX) + 'px';
            el.style.top = startTop + (e.clientY - startY) + 'px';
            el.style.right = 'auto';
            el.style.bottom = 'auto';
            el.style.position = 'fixed';
        });
        document.addEventListener('mouseup', () => { if (isDown) { isDown=false; document.body.style.userSelect=''; }});
    })(box);

    // Footer
    const footer = document.createElement('div');
    footer.style.marginTop = '6px';
    footer.style.fontSize = '11px';
    footer.innerHTML = `Owned and maintained by <a href="https://github.com/crysticat" target="_blank" style="color:#6cf">crysticat</a>`;
    content.appendChild(footer);

    console.log('%cTriangulet opener loaded', 'font-size:16px;color:green');
})();
````

---

end of continue.md
