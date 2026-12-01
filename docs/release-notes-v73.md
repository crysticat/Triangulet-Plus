# v73

- fixed the Windows auto-updater waiting behavior so it does not try to replace the running app after a timeout
- verify the staged update with SHA-256 before replacing the installed executable
- make updater replacement and relaunch errors visible instead of silently leaving the previous version running
- preserve the previous executable if the update replacement fails
- include Windows and Mac builds (Intel and Apple Silicon)

If an update fails, the app now shows an error and writes details to `update-helper-error.log` beside the downloaded update file.