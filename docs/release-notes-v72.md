# v72

- Fixed website window detection so Open website and Sign in reveal the actual embedded Triangulet window.
- Open website now navigates to the sign-in page when no website session is active.
- Reworked Start opening to send the start request directly to the website opener and wait for the site session and capsule UI.
- Start now queues capsule selection while the website opener is still loading and selects a valid capsule if a fresh setup has none selected.
- Replaced the Discord test-message button with a Test relogin button in Settings.
- Test relogin visits the website logout page, tries the saved login, and reports whether the session was restored.
- Automatic renewal remains scheduled for 59 minutes and 20 seconds after a live website session is detected.
- Windows and macOS builds use the same v72 version.
