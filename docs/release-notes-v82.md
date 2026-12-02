# Triangulet Plus v82

- Test relogin now explicitly clicks and focuses the username field, clears and types the saved username, then clicks and types the saved password.
- Dispatches input/change events after setting each field so the website login form can process the entered values.
- Clicks the visible Login/Log in/Sign in submit button after both fields are filled, with a form-submit fallback.
- Keeps the 1-second form-render delay and short pauses between username, password, and submit actions.
- Preserves the running state during automatic token renewal and resumes the opener after the refreshed website token is available.
- The manual Test relogin also resumes opening if it was running before the test.
- Adds regression checks for the explicit field clicks, typing sequence, and submit click.
- Updates updater asset recognition and release packaging to v82.
