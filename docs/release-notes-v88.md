# Triangulet Plus v88

- Fixed the relogin resume race: the new login document no longer reports a false stopped heartbeat before the bridge records that the previous opener was running.
- After the website session is restored, the app reselects the dashboard capsule and sends the Start command to the website opener's actual Start control.
- Added a regression test to prevent the login-navigation heartbeat race from returning.
- Preserved existing sign-in, updater, themes, dashboard, and user data.
