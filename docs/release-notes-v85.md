# v85

- Fixed the embedded website window stealing focus: background startup and readiness checks no longer activate it. Only the explicit Open website action reveals the browser.
- Fixed the Open website action when the browser process is still starting by waiting for its window handle before revealing it.
- Improved password autofill completion by dispatching the final change event and blurring the live password field before submitting.
- Preserved automatic token renewal and resuming opening after renewal, Titan One styling, and the existing updater behavior.
