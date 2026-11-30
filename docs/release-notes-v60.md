# triangulet plus v60

## windows

- adds username and password fields to the dashboard's website sign-in card.
- saves sign-in details locally using Windows DPAPI protection.
- fills and submits the real Triangulet login form on the exact Triangulet website origin; it does not use a separate login API.
- leaves Cloudflare verification for the user to complete normally.
- enables auto open by default: after website sign-in, loads capsules and inventory, applies the dashboard target, and starts website opener.
- adds an **auto open** setting so users can sign in without automatically opening.
- sets website opener' configured delay to 0.01 ms; actual browser scheduling and network latency may be longer.
- updates the opener branding to Triangulet Plus, credits crysticatt as owner/maintainer, and keeps website opener credited for the original opener implementation.

## mac

- includes updated app bundles for intel and apple silicon.
- keeps the existing local dashboard and app-side opener.

## notes

- saved credentials remain on the user's device and are protected by the operating system.
- Cloudflare verification remains manual.
- this is an unofficial fan-made application.
