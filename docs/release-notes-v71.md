# v71

- Fixed the Start opening flow: it opens the website window immediately, waits for the capsule list, and retries while the website is initializing.
- Fixed Open website when the embedded browser is still starting; it now reveals the existing browser window as soon as it is ready instead of silently doing nothing.
- Improved automatic session renewal by sending the browser from logout to the sign-in page so saved credentials can be filled again.
- Cleaned up update prompts and release notes so Markdown stars and formatting characters are not shown literally.
- Added a blue Windows title bar, matching border, and rounded native window corners.
- Windows and macOS builds use the same v71 version.
