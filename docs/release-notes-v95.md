# Triangulet Plus v95

- Fixed session-renewal resume so the website opener Start command is sent immediately when the renewed `tokenraw` session is detected.
- The app no longer waits for dashboard capsule and inventory refreshes before requesting Start.
- If no capsule is configured, the website opener can select the first available capsule itself.
- Dashboard capsule/inventory refresh now runs after the website opener reports that it is opening.
- Added a regression test ensuring opener resume is requested before dashboard refresh.
- Preserves existing features, themes, and updater/release packaging.
- Cloudflare verification remains manual.
