# triangulet plus

triangulet plus is an unofficial companion for legacy triangulet. the windows app has its own dashboard, while the real triangulet website runs in an embedded browser for sign-in and the capsule opener.

## download

get the latest files from the [releases page](../../releases/latest).

| system | file | what it is |
|---|---|---|
| windows 10 or 11 | `TrianguletPlus-Setup-v64.exe` | installer with start menu and desktop shortcuts |
| windows | `TrianguletPlus-v64.exe` | portable version; no install needed |
| windows | `TrianguletOpener-v64.exe` | compatibility copy of the portable app |
| windows | `TrianguletPlus-Windows-v64.zip` | portable app, installer, and release notes |
| mac | `TrianguletPlus-mac-v64.zip` | app bundles for intel and apple silicon |

the windows app uses the microsoft edge webview2 runtime. most windows 10 and 11 computers already have it. the mac package includes an install script and separate app bundles for both mac processor types.

v64 keeps the signed-in Triangulet website window hidden on startup and prevents duplicate embedded website windows. Use the website button in the dashboard or tray to show the existing window. The website session is refreshed at 59 minutes 30 seconds so the app can sign in again before the one-hour token expires.

## windows: save your website login

the dashboard has username and password fields in the **website sign-in** card.

1. enter your Triangulet username and password in the app.
2. select **save login**.
3. open the website window. triangulet plus fills and submits the real Triangulet sign-in form for you.
4. complete any Cloudflare verification yourself if it appears.

the app saves the password locally using Windows DPAPI protection. the sign-in helper only runs on `https://tri.pengpowers.xyz` and fills the site's actual login form; it does not send your password to a separate login API. credentials are not sent to ChatGPT or a third-party service.

## auto open

**auto open** is enabled by default. after the website session signs in, the app loads your capsule list and inventory, applies the dashboard's current mode and capsule target, then starts website opener. Turn **auto open** off in the dashboard to sign in without starting openings. The separate **run at startup** setting controls whether the app itself launches when Windows starts.

## dashboard and capsule modes

the app dashboard includes trians, stats, hunt, log, history, auction, luck with eta, and wishlist.

the mode selector also updates the capsule selected in the website opener:

- **fixed** uses the capsule you select in the dashboard.
- **next** advances to the next capsule after a mystical.
- **hunt** chooses capsules using the app's mystical-odds ranking.
- **least** targets the trian you own the fewest of, then selects that trian's capsule. for example, when the least-owned target belongs to Space, website opener switches to Space.
- **wish** does the same for trians on your wishlist.

the website opener delay is customizable in the dashboard and syncs to the live website opener. The default is **0.01 ms**. This is a requested timer value, not a guaranteed real-world interval: browsers may round timer delays and clamp repeated timers, while network response time also affects how quickly capsules can open.

successful website opener pulls are synced back into the app's stats, history, luck, and wishlist calculations. the dashboard's mystical goal also stops website opener. the auction page submits through the same signed-in website session.

closing the website window hides it in the system tray; it does not quit the app. reopen it from the account card or the tray menu.

## mac: how it works

the mac build keeps its separate local dashboard and app-side opener. the Windows embedded website sign-in bridge is Windows-only. the Mac package includes both app bundles:

- `Triangulet Plus (Intel).app` for intel macs
- `Triangulet Plus (Apple Silicon).app` for apple silicon macs

to install, unzip the package and run `install.command`. it copies the matching app to `/Applications`. because the app is not notarized, macos may ask you to confirm the first launch: control-click the app, choose **open**, and confirm.

## files and privacy

the app stores settings and local logs on your computer. on Windows, saved sign-in details are protected with DPAPI. do not share your app data folder or diagnostic logs without checking them first; they may contain account names, settings, or other details about your use.

the Windows website helper only fills the real Triangulet login form on the Triangulet origin. it does not bypass Cloudflare. complete browser checks yourself.

## build from source

you need go 1.22 or newer. from the repository folder:

```sh
cd src
go test ./...
go build -trimpath -o triangulet-plus .
```

the github release workflow builds the windows installer and portable files, plus mac app bundles for intel and apple silicon.

## ownership and credits

the project is maintained by **crysticat**. the website opener is bundled in `src/CapsuleOpener_MENU.js`.

this is an unofficial fan-made application and is not affiliated with triangulet or its owner. use it responsibly and follow the site's rules. the source is available under the mit license.
