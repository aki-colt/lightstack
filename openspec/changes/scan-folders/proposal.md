## Why

This is a pre-release product. A general legacy conversion and downgrade product is no longer a release gate. Handle the owner's data privately as a one-off copy with verification before any cutover. Keep the existing offline tools for that purpose. Never bundle snapshots.

## What Changes

- Let an operator expose named media trees and authorize specific managers. Use a shared directory picker for local and remote profiles.
- Persist extra scan roots and optional upload targets. Removing a root only changes the index. Preserve original bytes, imported objects, metadata, memberships, bookmarks and progress.
- Keep the existing primary library identity and previously configured upload labels stable.

## Impact

Adds database revision 10, shared commands and operator flags. Existing profiles do not start scanning other folders automatically. Removing the old release gate does not waive regression or backup requirements for new-version upgrades.
