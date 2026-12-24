## Why

Importing a selected public domain artwork should allow browsing to continue. Users need to see the outcome and stop a pending transfer without granting a new download capability.

## What Changes

- Add an in-memory queue for explicit artwork imports with account-private history and session cancellation.
- Reuse the artwork provider, its fresh selection checks, and managed import receipts. Keep synchronous imports available.
- Offer list, cancel, manual retry and clear commands. Report a capability flag in the library view.

## Impact

No new source, network destination, database schema, background search or automatic retry. A restart loses task history and keeps committed media.
