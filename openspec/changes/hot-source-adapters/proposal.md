## Why
Keep search responsive while operators update source adapters. Bound Lua residency across all sources and accounts.

## What Changes
- Share one local VM or a bounded server pool. Apply resource limits and isolate per-request environments.
- Install opt-in, reviewed metadata adapters for granted connectors from a private local mirror of the shared index. Keep routing, grants, identity and transport in Go.

## Impact
Existing embedded adapters remain the default. Remote clients never load Lua. No database or protocol changes.
