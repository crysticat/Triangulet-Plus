# triangulet plus

An unofficial desktop companion for legacy Triangulet. It brings capsule controls, collection tracking, and your opening history into one place, while keeping the Triangulet website at the center of the experience.

[**Download the latest release**](../../releases/latest) · [Open Triangulet](https://tri.pengpowers.xyz)

## what you get

| system | file | what it is |
|---|---|---|
| windows 10 or 11 | `TrianguletPlus-Setup-v96.exe` | installer with start menu and desktop shortcuts |
| windows | `TrianguletPlus-v96.exe` | portable version; no install needed |
| windows | `TrianguletOpener-v96.exe` | compatibility copy of the portable app |
| windows | `TrianguletPlus-Windows-v96.zip` | portable app, installer, and release notes |
| mac | `TrianguletPlus-mac-v96.zip` | app bundles for intel and apple silicon |
- **Collection dashboard** — browse your trians, stats, opening history, and logs.
- **Capsule controls** — choose a target or let the app pick one based on your goals.
- **Hunt tools** — check mystical odds, luck, and estimated time to your next goal.
- **Wishlist** — keep track of the trians you want and target their capsules.
- **Auction tools** — access the auction section using your signed-in website session.
- **Background support** — keep the app running in the tray and bring the website window back when you need it.

## downloads

Choose from five built-in app themes in Settings: red, green, blue, dark, and white. The former light theme is now named white; older settings are migrated automatically.

v78 keeps the signed-in Triangulet website window hidden on startup and offers five themes: red, green, blue, dark, and white and prevents duplicate embedded website windows. Use the website button in the dashboard or tray to show the existing window. Website session renewal is scheduled before token expiry and survives page navigation. Renewal now waits one second before logout, one second before redirecting to login, and one second between username/password/sign-in actions. v96 persists the opener's running intent during active heartbeats and restores it through scheduled and session-error relogins; explicit Stop clears that resume marker. If the site rejects a session (401/403), the opener starts the saved-login flow; Cloudflare checks still require manual completion.
Get the newest version from the [releases page](../../releases/latest).

| platform | download |
| --- | --- |
| Windows 10/11 | Installer or portable .exe |
| macOS — Intel | Included in the macOS app bundle |
| macOS — Apple Silicon | Included in the macOS app bundle |

The macOS ZIP contains both app bundles. Separate Mac updater binaries may also appear in a release; most users should download the ZIP.

Windows uses Microsoft Edge WebView2. It is already installed on most Windows 10 and 11 computers.

## getting started on Windows

1. Download and install Triangulet Plus, or use the portable executable.
2. Open the app and enter your Triangulet username and password in the website sign-in section.
3. Select **save login** to store your details locally.
4. Open the website window. Triangulet Plus fills the real Triangulet sign-in form for you.
5. Complete any Cloudflare check yourself if one appears.

**auto open** is enabled by default. after the website session signs in, the app loads your capsule list and inventory, applies the dashboard's current mode and capsule target, then starts website opener. Turn **auto open** off in the dashboard to sign in without starting openings. The separate **run at startup** setting controls whether the app itself launches when Windows starts.
Saved Windows credentials are protected with Windows DPAPI. The sign-in helper is restricted to the Triangulet website and fills its normal login form; it does not use a separate password-submission service.

## opening capsules

On Windows, the signed-in Triangulet website handles capsule openings. Triangulet Plus reads the session and opening results to keep the dashboard's collection and stats up to date.

The capsule modes are:

- **fixed** uses the capsule you select in the dashboard.
- **next** advances to the next capsule after a mystical.
- **hunt** chooses capsules using the app's mystical-odds ranking.
- **least** targets the trian you own the fewest of, then selects that trian's capsule. for example, when the least-owned target belongs to Space, website opener switches to Space.
- **wish** does the same for trians on your wishlist.

the website opener delay is customizable in the dashboard and syncs to the live website opener. The default is **0.01 ms**. This is a requested timer value, not a guaranteed real-world interval: browsers may round timer delays and clamp repeated timers, while network response time also affects how quickly capsules can open.

successful website opener pulls are synced back into the app's stats, history, luck, and wishlist calculations. the dashboard's mystical goal also stops website opener. the auction page submits through the same signed-in website session.
- **Fixed** — keep opening the capsule you selected.
- **Next** — move to the next capsule after a mystical.
- **Hunt** — choose capsules using their mystical odds.
- **Least** — target the trian you own the fewest of, then use its capsule.
- **Wish** — target trians on your wishlist.

**Auto open** can start opening once the website session is ready. The separate **run at startup** setting controls whether the app launches when you sign in to your computer.

The configured opener timer is **0.01 ms**. That is a timer setting, not a guaranteed real-world opening rate. Browser scheduling, site responses, and network speed all affect the actual pace.

Closing the Windows website window hides it; Triangulet Plus stays available in the system tray. Use the app or tray menu to bring the window back. The app also prevents a second copy from starting when one is already running.

## macOS

The macOS release includes separate builds for Intel and Apple Silicon. Its dashboard and opener integration are different from the Windows embedded-website flow; the Windows website sign-in helper is Windows-only.

To install:

1. Download and unzip the macOS ZIP from the latest release.
2. Run install.command. It copies the matching app to /Applications.
3. Open Triangulet Plus from Applications.

The app is not notarized, so macOS may block the first launch. When that happens, Control-click the app, choose **Open**, and confirm.

## privacy and troubleshooting

Settings, logs, and other app data are stored locally on your computer. On Windows, saved sign-in details are protected with DPAPI. Diagnostic logs may include account names or usage details, so check them before sharing.

Cloudflare verification is always manual. Triangulet Plus does not bypass website checks, and sign-in or opening behavior can be affected by changes or downtime on the Triangulet site.

## building from source

You need Go 1.22 or newer.

    cd src
    go test ./...
    go build -trimpath -o triangulet-plus .

The GitHub Actions release workflow builds the Windows installer and portable app, along with macOS app bundles for Intel and Apple Silicon.

the project is maintained by **crysticat**. the website opener is bundled in `src/CapsuleOpener_MENU.js`.
## about

Maintained by **crysticatt** and released under the MIT License.

Triangulet Plus is an unofficial fan-made project. It is not affiliated with, endorsed by, or operated by Triangulet or its owner. Use it responsibly and follow the website's rules.


## performance diagnostics (v80)

Settings has two copy buttons: **Copy steps 1-5** copies the performance optimization checklist, and **Copy F12 measurement guide** copies a browser DevTools Network walkthrough. It explains identifying the normal pack-opening request, reading its Timing breakdown (including TTFB and Content Download), recording request counts/durations/status codes, calculating successful packs per second, and comparing network wait with client rendering. The guide warns not to share cookies, authorization headers, tokens, or sensitive payloads, and not to replay or modify requests.
