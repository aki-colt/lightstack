## Why

A shared private server may dedicate a path to Lightstack. Browser assets, sessions and desktop playback must agree on that path.

## What Changes

- Add an optional server mount path and reject ambiguous addresses before connecting.
- Keep the root default. Scope login and logout cookies to the configured path.

## Capabilities

### New Capabilities

- `mounted-library` covers direct service under an explicit path.

## Impact

Go HTTP routing, remote connection validation, packaging documentation and tests. Existing library state is unchanged. No proxy or network changes.
