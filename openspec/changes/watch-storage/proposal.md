## Why
A read-only watch cannot receive uploads. Opening a conventional writable tree enumerates all existing media before the service listens.

## What Changes
Add repeatable server watch-storage grants. Separate write admission from the watch schedule, preserve named watch identities, and rebuild protected upload receipts in the background. Keep existing grants compatible.
