# v73

- fix Start opening by queueing the command while the website opener initializes and falling back to its visible Start control
- report when the website accepts the Start request instead of waiting indefinitely for a delayed status callback
- prevent an outdated saved capsule name from blocking Start; fall back to the website's available capsule
- show the website window while Start is waiting for sign-in or the opener
- fixed the Windows auto-updater waiting behavior so it does not try to replace the running app after a timeout
- verify the staged update with SHA-256 before replacing the installed executable
- handle the updater helper starting after the old process already exited, without falsely aborting the update
- make updater replacement and relaunch errors visible instead of silently leaving the previous version running
- preserve the previous executable if the update replacement fails
- include Windows and Mac builds (Intel and Apple Silicon)

If an update fails, the app now shows an error and writes details to `update-helper-error.log` beside the downloaded update file.