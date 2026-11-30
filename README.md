# triangulet plus

An unofficial desktop companion for legacy Triangulet. It brings capsule controls, collection tracking, and your opening history into one place, while keeping the Triangulet website at the center of the experience.

[**Download the latest release**](../../releases/latest) · [Open Triangulet](https://tri.pengpowers.xyz)

## what you get

- **Collection dashboard** — browse your trians, stats, opening history, and logs.
- **Capsule controls** — choose a target or let the app pick one based on your goals.
- **Hunt tools** — check mystical odds, luck, and estimated time to your next goal.
- **Wishlist** — keep track of the trians you want and target their capsules.
- **Auction tools** — access the auction section using your signed-in website session.
- **Background support** — keep the app running in the tray and bring the website window back when you need it.

## downloads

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

Saved Windows credentials are protected with Windows DPAPI. The sign-in helper is restricted to the Triangulet website and fills its normal login form; it does not use a separate password-submission service.

## opening capsules

On Windows, the signed-in Triangulet website handles capsule openings. Triangulet Plus reads the session and opening results to keep the dashboard's collection and stats up to date.

The capsule modes are:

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

1. Download and unzip TrianguletPlus-mac-vXX.zip from the latest release.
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

## about

Maintained by **crysticatt** and released under the MIT License.

Triangulet Plus is an unofficial fan-made project. It is not affiliated with, endorsed by, or operated by Triangulet or its owner. Use it responsibly and follow the website's rules.
