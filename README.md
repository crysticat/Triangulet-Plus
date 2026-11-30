# triangulet plus

an unofficial companion for legacy triangulet. the windows app has its own dashboard, while the real triangulet website runs in a separate embedded browser window for sign-in and bmincs' capsule opener.

## download

get the latest files from the [releases page](../../releases/latest).

| system | file | what it is |
|---|---|---|
| windows 10 or 11 | `TrianguletPlus-Setup-v59.exe` | installer with start menu and desktop shortcuts |
| windows | `TrianguletPlus-v59.exe` | portable version; no install needed |
| windows | `TrianguletOpener-v59.exe` | compatibility copy of the portable app |
| windows | `TrianguletPlus-Windows-v59.zip` | portable app, installer, and release notes |
| mac | `TrianguletPlus-mac-v59.zip` | app bundles for intel and apple silicon |

the windows app uses the microsoft edge webview2 runtime. most windows 10 and 11 computers already have it. the mac package includes an install script and separate app bundles for both mac processor types.

## windows: dashboard and website opener

the app dashboard is the main app window. it brings back the trians, stats, hunt, log, history, auction, luck, and wishlist pages. the luck page includes the eta estimates.

the separate website window is where you sign in to triangulet and where bmincs' original capsule opener runs.

1. open triangulet plus.
2. use **open website** in the account card.
3. sign in to triangulet and complete any cloudflare check normally.
4. wait for the capsule opener to appear in the website window.

the dashboard and website share the signed-in session. the app reads inventory, coins, capsule odds, and auction data through the website window, and bmincs' successful pulls are synced back into the app's stats, history, luck, and wishlist calculations. there is no separate token paste or second app-side login.

the app's **start opening** and **stop opening** button controls bmincs' own opener. its delay is set to 100 ms (0.1 seconds). actual opening speed also depends on the site's response time and account limits.

## capsule modes

the mode selector in the dashboard also updates the capsule selected in bmincs' website opener.

- **fixed** uses the capsule you select in the dashboard.
- **next** advances to the next capsule after a mystical.
- **hunt** chooses capsules using the app's mystical-odds ranking.
- **least** targets the trian you own the fewest of, then selects that trian's capsule. for example, when the least-owned target belongs to Space, bmincs is switched to Space.
- **wish** does the same for trians on your wishlist.

the dashboard keeps the existing coin, inventory, stats, history, and mystical-goal behavior. the auction page submits listings through the same signed-in website session. when the mystical goal is reached, the app stops bmincs' opener.

closing the website window hides it in the system tray; it does not quit the app. reopen it from the account card or the tray menu.

## mac: how it works

the mac build is separate from the windows webview version. it starts the existing local dashboard and opens that dashboard in your default browser. capsule opening and the dashboard controls continue to use the mac build's existing app-side engine; the embedded website opener bridge described above is windows-only.

the zip contains both app bundles:

- `Triangulet Plus (Intel).app` for intel macs
- `Triangulet Plus (Apple Silicon).app` for apple silicon macs

to install, unzip the package and run `install.command`. it copies the matching app to `/Applications`. because the app is not notarized, macos may ask you to confirm the first launch: control-click the app, choose **open**, and confirm.

## files and privacy

the app stores its settings and local logs on your computer. do not share your app data folder or diagnostic logs without checking them first. they may contain account names, settings, or other details about your use.

the windows website opener uses the session you create by signing in to the real website. the app does not bypass cloudflare or automate website sign-in. complete browser checks yourself.

## build from source

you need go 1.22 or newer. from the repository folder:

```sh
cd src
go test ./...
go build -trimpath -o triangulet-plus .
```

the github release workflow builds the windows installer and portable files, plus mac app bundles for intel and apple silicon.

## credits and disclaimer

the original capsule opener script is by bmincs and is included as `src/CapsuleOpener_MENU.js`. this project is an unofficial fan-made application and is not affiliated with triangulet or its owner. use it responsibly and follow the site's rules.

the source is available under the mit license.
