# v86

- Fixed Windows self-updates to download and run the versioned Setup installer after the app exits cleanly. Setup replaces the installed app, preserves user settings, and launches the new version.
- Added clearer updater handoff error logging so a failed installer launch does not silently leave the old version running.
- Added a periodic website-opener status heartbeat so the desktop Start/Stop button stays synchronized with the website opener.
- Expire stale opener status when the website window stops reporting, preventing the desktop panel from remaining stuck on Stop.
- Preserved the website opener, automatic session renewal, Titan One styling, and existing app data.
