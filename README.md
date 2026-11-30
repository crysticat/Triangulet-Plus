# triangulet plus

an unofficial companion for legacy triangulet. on windows, the real website is the main window and the capsule opener runs inside its signed-in browser session. on mac, the app still uses its separate dashboard.

## download

get the latest files from the [releases page](../../releases/latest).

| system | file | what it is |
|---|---|---|
| windows 10 or 11 | `TrianguletPlus-Setup-v57.exe` | installer with start menu and desktop shortcuts |
| windows | `TrianguletPlus-v57.exe` | portable version; no install needed |
| windows | `TrianguletOpener-v57.exe` | compatibility copy of the portable app |
| windows | `TrianguletPlus-Windows-v57.zip` | portable app, installer, and release notes |
| mac | `TrianguletPlus-mac-v57.zip` | app bundles for intel and apple silicon |

the windows app uses the microsoft edge webview2 runtime. most windows 10 and 11 computers already have it. the mac package includes an install script and separate app bundles for both mac processor types.

## windows: how it works

the website is the app's main window. triangulet itself handles sign-in, and the app does not ask you to paste a token or sign in through a separate native login form.

1. open triangulet plus.
2. sign in to triangulet in the website window.
3. complete any cloudflare check the normal way.
4. once the site has loaded your account, the original capsule opener appears on the page. choose a capsule and press **start**.

the app runs the original `src/CapsuleOpener_MENU.js` script in the website's own page context. requests are made from that signed-in page, with the site's cookies and the current `triangulet.tokenraw` value. the token is read again for each request, so the opener does not keep using an old token if the website replaces it during the session.

when the site returns an http 400 response with a message that clearly indicates a session reset or opening limit, the opener stops and takes the website to `/logout`. sign in again there if the site asks. other http 400 errors are shown as errors and do not automatically log you out.

closing the website window hides it in the system tray; it does not quit the app. click the tray icon to bring it back. right-click the tray icon for **website / sign in**, **open app settings**, and **quit**.

the small native panel is secondary on windows. it only handles app appearance, updates, and diagnostics. its old capsule, worker, and statistics controls are not used by the website opener.

## mac: how it works

the mac build is separate from the windows webview version. it starts the existing local dashboard and opens that dashboard in your default browser. capsule opening and the dashboard controls continue to use the mac build's existing app-side engine; the embedded website script integration described above is windows-only.

the zip contains both app bundles:

- `Triangulet Plus (Intel).app` for intel macs
- `Triangulet Plus (Apple Silicon).app` for apple silicon macs

to install, unzip the package and run `install.command`. it copies the matching app to `/Applications`. because the app is not notarized, macos may ask you to confirm the first launch: control-click the app, choose **open**, and confirm.

## what's included

- the original capsule opener interface by bmincs, running on the actual triangulet website on windows
- normal website sign-in and cloudflare verification
- live reading of the site's current token for each opener request
- specific session-reset handling that stops and opens the site's logout page
- a system tray app that can keep the website window tucked away
- a secondary settings window and local app preferences
- mac builds for intel and apple silicon

opening speed and account limits are controlled by the site and your connection. using automation or opening too quickly may cause the site to limit your account. use it at your own risk.

## files and privacy

the app stores its settings and local logs on your computer. do not share your app data folder or diagnostic logs without checking them first. they may contain account names, settings, or other details about your use.

the windows website opener uses the site session you create by signing in to the real website. it does not bypass cloudflare or use a hidden login. complete browser checks yourself.

## build from source

you need go 1.22 or newer. from the repository folder:

```sh
cd src
go test ./...
go build -trimpath -o triangulet-plus .
```

the windows release workflow also builds the installer and packages the windows and mac files.

## credits and disclaimer

the original capsule opener script is by bmincs and is included as `src/CapsuleOpener_MENU.js`. this project is an unofficial fan-made application and is not affiliated with triangulet or its owner. use it responsibly and follow the site's rules.

the source is available under the mit license.
