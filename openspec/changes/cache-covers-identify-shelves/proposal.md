## Why
Remounting a page discards decoded covers. Folder keys double as display names, preventing distinct collections with the same title.

## What Changes
- Cache decoded thumbnails per signed-in client and merge concurrent loads.
- Separate account-scoped collection identity from editable, repeatable labels.

## Impact
MyGo client, shared protocol and additive SQL migration. Back up the database before upgrading.
