# Triangulet Plus v106

small maintenance release on top of v105 (windows only).

- saving a backup no longer builds its list of folders by writing over another entry of the same list. the backup still goes to your Desktop first, then to the app folder if that fails. this was a code cleanup and does not change what you see.
- the v105 release notes no longer say the build tests on mac.
- no mac files are built or published.

i looked for more bugs and did not find any others that i could confirm. the windows build is checked by the release workflow, not in my sandbox.
