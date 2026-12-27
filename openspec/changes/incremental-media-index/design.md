## Decisions
Use the existing SQL store for versioned observations scoped by library and pinned root. Never store a directory tree. Read directory listings on demand. A matching entry is a hint, not an open file handle. Validate authorization, file identity, size and timestamps before reuse. Perform actual content checks for changed media, preserve checked versions across moves only with corroborating identity. Keep legacy digests and validate sidecars. Bound simultaneous work and queue length. Disable the fast path on platforms without reliable identity.

## Rollout
Upgrade an isolated copy first. Stop and snapshot database with the matching release before upgrading. Roll back by restoring both. No production service writes during development.
