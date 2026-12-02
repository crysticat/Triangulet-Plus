# Triangulet Plus v81

- Fixed the Test relogin flow by waiting 1 second after the sign-in page opens before requesting saved credentials and filling the login form.
- Added a regression test for the exact one-second login-form delay.
- Preserved the existing saved-login storage and the Start opening handler.
- Updated updater asset recognition and release packaging for v81.

Windows and macOS packages are built by the v81 release workflow.
