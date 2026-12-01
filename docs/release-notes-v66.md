# Triangulet Plus v66

- Fixes the Website / Sign in browser window reveal when WebView2 is still initializing.
- Fixes Start opening so the dashboard queues one startup attempt instead of silently timing out or stacking repeated warning dialogs.
- Prevents repeated capsule-loading retries while startup is waiting and verifies the capsule selection command before starting.
- Keeps the v65 website session refresh, editable delay, scrolling fixes, and cleaner Discord capsule count.
- Includes Windows and macOS release builds.

The website controls its own login and may still require a manual Cloudflare verification. Browser timers are approximate, so a delay such as 0.01 ms is a requested value, not a guaranteed interval.
