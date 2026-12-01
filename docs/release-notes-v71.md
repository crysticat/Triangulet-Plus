# v71

- Fixed the Start opening flow: it opens the website window immediately, waits for the capsule list, and retries while the website is initializing.
- Fixed Open website when the embedded browser is still starting; it now reveals the existing browser window as soon as it is ready instead of silently doing nothing.
- Automatic website session renewal now visits tri.pengpowers.xyz/logout every 59 minutes and 20 seconds, then returns to sign-in and fills the saved credentials. Sign-in retries are limited to three attempts if the site leaves the login form open.
- Cleaned up update prompts and release notes so Markdown stars and formatting characters are not shown literally.
- Added a blue Windows title bar, matching border, and rounded native window corners.
- Windows and macOS builds use the same v71 version.
