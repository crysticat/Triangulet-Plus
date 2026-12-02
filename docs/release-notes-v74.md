# v74

- fix the Windows update relaunch mutex handoff: the updated app now opens and waits for the existing mutex instead of repeatedly creating the mutex it already owns
- wait for the previous app instance to fully release its single-instance lock before continuing startup
- retain the acquired mutex handle for the lifetime of the updated app so it does not incorrectly exit as "already running"
- keep the previous executable in place if an update replacement fails
- include Windows and Mac builds (Intel and Apple Silicon)

If v73's updater closes without updating, download and run the v74 installer once to replace it. Subsequent updates use the corrected mutex handoff.
