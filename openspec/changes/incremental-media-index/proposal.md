## Why
Repeated video hashing and serial publication delay access to watched media after each restart.

## What Changes
- Persist validated file observations on SSD and update changed rows only.
- Scan watched roots with bounded work, incremental reconciliation, and no directory mirror.
- Retain existing identities on upgrade, membership and progress on confirmed external moves.

## Impact
Store schema, Go media inspection, directory browsing, folder scheduler and integration tests.
