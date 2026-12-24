## Why

Discovery users need an explicit way to preview and save an openly licensed image to a chosen library destination without handing arbitrary URLs to a server.

## What Changes

- Add an opt-in Art Institute of Chicago catalog. Use the [official public domain search filter and IIIF service](https://api.artic.edu/docs/) and a reviewed, embedded Lua projection.
- Show metadata and a canonical museum link. An explicit preview or import action can request the recommended 843 px JPEG for a fresh result.
- Preserve host control over request limits, image validation, authorization and the existing import flow.

## Impact

New provider ID `artic`, optional image identifier and explicit actions in discovery. No bundled images, automatic downloads or new third-party dependencies.
