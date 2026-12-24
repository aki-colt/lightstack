## Why
Native users need to move between a local library and a mounted server without restarting or sharing credentials between deployments.

## What Changes
- Publish a random durable per-library and mount identity and protocol version.
- Inspect targets anonymously and bind native access to the selected identity.
- Add an in-window switcher and keep web clients same-origin.

## Impact
Schema 11 is additive. Existing native credentials scoped only by URL are deliberately not reused. TLS remains the trust anchor.
