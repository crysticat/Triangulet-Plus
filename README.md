<div align="center">

# 🔺 triangulet plus

**a tray app for [legacy triangulet](https://tri.pengpowers.xyz) that opens capsules for you, signs back in by itself, and keeps track of what you pull.**

![windows](https://img.shields.io/badge/windows-10%20%7C%2011-0078d4?logo=windows&logoColor=white)
![mac](https://img.shields.io/badge/mac-apple%20silicon%20%7C%20intel-555555?logo=apple&logoColor=white)
![go](https://img.shields.io/badge/built%20with-go-00add8?logo=go&logoColor=white)
![license](https://img.shields.io/badge/license-mit-green)

**[download](#-download)** · **[features](#-features)** · **[how it works](#-how-it-works)** · **[settings](#-settings)** · **[build from source](#-build-from-source)** · **[credits](#-credits)**

</div>

---

> [!WARNING]
> **unofficial.** this is a fan-made app and has nothing to do with triangulet or its owner. it acts as your account, so opening a lot, very fast, can get an account limited or banned. use it at your own risk.

## 🧭 new here? start with howitworks.md

[**`docs/howitworks.md`**](docs/howitworks.md) explains the whole project in plain words: what the app is, how every part works, the story of each version, how a release is built from nothing, and the rules to follow. it's written so someone with only this repo can rebuild a release from scratch. read it first if you want to work on the code.

## ✨ highlights

- 🌐 **the real site, in a window.** the app shows the actual triangulet website, runs the capsule opener inside it, and puts a dashboard on top.
- 🫥 **lives in the tray.** close the window and it keeps going. click the tray icon to bring it back.
- 🔑 **signs itself back in.** the site's login runs out after about an hour. the app signs out and in again and keeps opening.
- 📊 **knows what you have.** your collection, odds, luck, history and auction in one place.
- 🔄 **updates itself.** checks github, verifies the download, installs and restarts. you can also go back to an older version.

## 🖼️ screenshots

<div align="center">

<a href="docs/web-trians.png"><img src="docs/web-trians.png" width="720" alt="the trians tab"></a>

**the trians tab: what you own, what's missing, and how far along you are**

</div>

## 🧩 features

| | feature | what it does |
|---|---|---|
| ✅ | **trians** | your whole collection with owned and missing, a progress bar and search |
| ✅ | **stats** | pulls per minute, rarity bars, packs since your last mystical |
| ✅ | **hunt** | the capsules with the best mystical odds right now |
| ✅ | **modes** | fixed, next, hunt, least (the trian you own the fewest of) and wish (your wishlist only) |
| ✅ | **log** | chroma, mystical and unique pulls |
| ✅ | **history** | capsules per hour or day, and your coins over time |
| ✅ | **auction** | put trians up for sale |
| ✅ | **luck** | how long a full collection should take, how lucky you've been, and a copy support report button |
| ✅ | **wishlist** | star the trians you want |
| ✅ | **themes** | red, green, blue, dark and white |
| ✅ | **discord activity** | shows "opening capsules" and your total on your discord profile |
| ✅ | **discord mystical alerts** | a message in a channel for every mystical, through a small cloudflare worker |
| ✅ | **updates and downgrades** | sha-256 checked installs, and a picker for older versions |
| 🧪 | **auto sign-in and renewal** | fills the real login page for you and signs back in every ~59 minutes. [^live] |
| 🧪 | **start / stop from the dashboard** | the dashboard controls the opener inside the website window. [^live] |
| 🍎 | **mac** | the older app: a dashboard in your browser. no website window yet |

**legend:** ✅ working · 🧪 built and tested by the build, but still being checked on real machines · 🍎 mac only

[^live]: the build can't open the real site or click through a real window, so these are the parts to report if something looks off.

## 📥 download

1. open the [latest release](../../releases/latest).
2. download the file for your system:

   | system | file | what it is |
   |---|---|---|
   | windows 10/11 | `trianguletplus-setup-vnn.exe` | the installer. no admin needed, keeps your settings on update. |
   | windows | `trianguletplus-vnn.exe` | portable. run it from any folder. |
   | windows | `trianguletplus-windows-vnn.zip` | both of the above plus the release notes. |
   | mac | `trianguletplus-mac-vnn.zip` | apple silicon and intel apps plus an install script. |

3. run it. windows may say **unknown publisher** because the app isn't code-signed: choose **more info**, then **run anyway**. on a mac, right-click the install script and choose **open** the first time.

**requirements:** windows needs the **microsoft edge webview2 runtime**. windows 11 and up-to-date windows 10 already have it. if the app says it can't start the browser, install it from microsoft and try again.

## 🚀 how it works

1. open the app. it shows the triangulet website in its own window.
2. sign in there and finish the cloudflare check if the site shows one. you do this yourself, like in any browser.
3. the app runs the capsule opener inside the signed-in page, and the dashboard shows what's happening.
4. close the window and it hides to the tray. use **exit** in the tray menu to really quit.

you can type your username and password into the dashboard so the app signs in for you. they're saved on your pc and protected with windows dpapi, and the app only ever types them into the real triangulet login page. **test relogin** in settings runs the whole sign-out and sign-in once so you can watch it work.

> [!NOTE]
> **no cloudflare bypass.** the app never solves or hides the site's check. if the site wants one, do it in the website window. if the site blocks the app anyway, that's the site's choice.

## ⚙️ settings

| setting | what it does |
|---|---|
| **auto open** | start opening as soon as you're signed in (on by default) |
| **delay** | the pause between opens, in milliseconds. browser timers are loose, so a tiny number like 0.01 means "as fast as the browser lets me", not an exact speed |
| **themes** | red, green, blue, dark, white |
| **discord** | activity status needs the discord desktop app. mystical alerts use [`docs/cloudflare-discord-relay-v75.js`](docs/cloudflare-discord-relay-v75.js). keep your webhook url in the worker's secret named `DISCORD_WEBHOOK_URL`, never in the app |
| **updates** | checks this repo's releases, downloads the installer, checks it against github's sha-256, then installs and restarts. you can turn it off |
| **previous versions** | pick an older release and install it. this turns automatic updating off so the app doesn't jump straight back. turn it on again in settings |
| **export debug log / copy support report** | for bug reports. secrets are left out, but read them before you share |

## 🍎 mac

the mac build is the older app: no window of its own, it runs in the background and shows a dashboard in your browser. the website window and the website opener are **windows only** for now, so on a mac the site's cloudflare check can still block the app.

## 🗂️ files and privacy

everything lives in `%appdata%\trianguletopener` (the old name is kept so updates carry your settings over): `config.json`, logs and history. the app only talks to the triangulet site, github (for updates), and discord if you turn that on.

## 🛠️ build from source

releases are built by github actions, so you don't need to build to get an update.

**prerequisites**

| tool | version | why |
|---|---|---|
| [go](https://go.dev/dl/) | 1.22 or newer | the whole app |
| python + pillow | any recent | makes the icon resource |
| titan one font | `src/assets/TitanOne.ttf` | the ui font (the workflow downloads it) |
| node | optional | runs the opener-loop test |

**build**

```sh
cd src
python tools/genres.py 98
go build -trimpath -ldflags="-s -w -H=windowsgui" -o trianguletplus.exe .
go test .
```

**how releases happen:** one workflow, [`.github/workflows/release.yml`](.github/workflows/release.yml), reads the version from `src/scene.go`. when a push to `main` has a new version and a matching `docs/release-notes-vnn.md`, it runs the tests, builds the windows installer and portable exe and the mac apps, and publishes the release. if that version's release already exists it does nothing.

the windows browser uses [go-webview](https://github.com/moxcomic/go-webview). everything else is the go standard library.

## 📁 project layout

| path | what's in it |
|---|---|
| [`src/`](src) | the app: opener engine, dashboard, windows ui, mac dashboard, updater |
| [`src/CapsuleOpener_MENU.js`](src/CapsuleOpener_MENU.js) | the opener script that runs inside the website page |
| [`src/installer/`](src/installer) | the windows installer |
| [`docs/`](docs) | release notes for every version, [`continue.md`](docs/continue.md) (the full project guide) and the discord relay worker |
| [`signing/`](signing) | notes and scripts for code signing |
| [`.github/workflows/`](.github/workflows) | the release workflow |

## 🤝 contributing

found a bug? open an issue and attach the **support report** from the luck tab (read it first and remove anything private). pull requests are welcome: run `go test .` before you open one.

## 🙏 credits

- owned and maintained by [crysticat](https://github.com/crysticat).
- ui font: titan one, under the sil open font license.

## 📄 license

[mit](LICENSE).

---

<div align="center">

made by crysticat · not affiliated with triangulet

</div>
