## Triangulet Plus v44

**Fixed**
- **"The site refused the login (HTTP 403 ... Just a moment...)".** The site now puts a Cloudflare check in front of its login, and no program can pass that check. The app now says so plainly and stops retrying, instead of hammering the site.

**New**
- **Paste token button** (under Save and log in; on the Mac dashboard, "Paste token"). Log in on the website, press F12, open Console, type `copy(triangulet.tokenraw)` and press Enter, then press Paste token in the app. All workers use it.
- **Updates now come from the `triangulet-plus` repo.** If it has no release yet, the old repo is checked too, so nobody gets stranded.

**Download**: Windows `TrianguletPlus-Setup-v44.exe` (installer) or `TrianguletPlus-v44.exe` (portable), Mac `TrianguletPlus-Mac-v44.zip`. Also upload the `TrianguletOpener-v44.exe` / `TrianguletOpener-mac-*-v44` copies so older versions can auto-update.
