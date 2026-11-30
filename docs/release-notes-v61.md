# triangulet plus v61

## updater fixes

- fixes Windows self-updating by handing the replacement to a separate PowerShell helper, waiting for the running app and website process to close, then swapping and relaunching the new executable.
- keeps the previous executable as a backup during the replacement.
- adds standalone Mac updater binaries for both Intel (`amd64`) and Apple Silicon (`arm64`), alongside the normal app bundle ZIP.
- adds release-asset and updater regression tests so the names published by the workflow match what each platform searches for.

## downloads

- Windows installer: `TrianguletPlus-Setup-v61.exe`
- Windows portable: `TrianguletPlus-v61.exe`
- Windows compatibility executable: `TrianguletOpener-v61.exe`
- Windows ZIP: `TrianguletPlus-Windows-v61.zip`
- Mac app bundle ZIP: `TrianguletPlus-mac-v61.zip`
- Mac Intel updater binary: `TrianguletPlus-mac-amd64-v61`
- Mac Apple Silicon updater binary: `TrianguletPlus-mac-arm64-v61`

## notes

- the Mac updater binaries are included for automatic replacement; normal Mac installation remains the app bundle ZIP.
- the existing Windows dashboard, protected website login, auto open behavior, and opener delay are unchanged.
- Cloudflare verification remains manual.
- this is an unofficial fan-made application.
