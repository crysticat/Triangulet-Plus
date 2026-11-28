## Triangulet Plus v45

**New**
- **Tokens get picked up by themselves.** The site's Cloudflare check blocks automatic login, so the app now watches the clipboard: copy a token and Triangulet Plus takes it, gives it to every worker and carries on. It only acts on text that is exactly a token, and you can turn it off (Settings > "Pick up copied tokens").
- **One-click bookmarklet.** Settings > Copy bookmarklet (Windows), or drag "Triangulet token" from Settings on the Mac dashboard, to your bookmarks bar. On the logged-in site, click it: it copies your token and the app does the rest.

**Still there**: the Paste token button, and the updater that checks `triangulet-plus` (then the old repo).

**Download**: Windows `TrianguletPlus-Setup-v45.exe` (installer) or `TrianguletPlus-v45.exe` (portable), Mac `TrianguletPlus-Mac-v45.zip`. Also upload the `TrianguletOpener-v45.exe` / `TrianguletOpener-mac-*-v45` copies so older versions can auto-update.
