# v84

- Fixed the website window repeatedly stealing foreground focus. It is brought forward once when Open website is clicked, then browser readiness checks run without activating the window.
- Fixed automatic sign-in when the username field causes the login form to re-render: the password field is located again after username entry, focused, filled, and verified before submitting.
- Preserved the existing opener, automatic token renewal/resume, Titan One UI, and updater behavior.
- Fixed the Start opening wait loop as well: it no longer repeatedly brings the website window to the foreground while waiting for sign-in or opener readiness.

