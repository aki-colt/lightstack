## Why

Readers and viewers need durable named locations independent of automatic resume. The previous application supports named video, novel and comic bookmarks. Preserve that behavior in the portable library before retiring any older features.

## What Changes

- Add per-account, per-library, per-edition named bookmarks in all three databases. Reuse the reader and player across desktop and Web.
- Extend read-only indexing with EPUB text in spine order and CBZ pages in natural order. Never unpack archives to disk.
- Test migrations and downgrade by restoring disposable snapshots. Leave existing production files and the React baseline unchanged.

## Capabilities

### New Capabilities

- `reading-and-bookmarks` covers the new portable reading formats and named locations.

## Impact

New SQL schema version, application and API commands, read-only media adapters and MyGo controls. No legacy database import in this increment.
