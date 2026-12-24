## Why

Move individual uploads from the legacy library into the portable application. Preserve explicit destination selection, descriptive fields and optional collection membership without granting clients arbitrary filesystem access.

## What Changes

- Offer local file selection in native and browser clients. Send a single work to a named destination with optional metadata and collection names.
- Support MP4, TXT, EPUB, CBZ, JPEG and PNG. Pack multiple selected pictures as a comic in selection order.
- Publish by committing the item and its owner's memberships together. Require explicit upload rights on remote servers.

## Capabilities

### New Capabilities

- `managed-imports` covers authenticated ingestion, read-after-write and recovery.

## Impact

New HTTP upload endpoint, explicit operator options, incrementally registered media and a new SQL schema version. Existing read-only sources, source plugins and the legacy database remain separate.
