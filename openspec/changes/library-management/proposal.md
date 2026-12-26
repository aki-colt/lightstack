## Why
The read-only deployment has an index but no way to inspect or control its folders. Named collection edges alone cannot represent empty folders or multiple paths. Audio must work in the same library as video.

## What Changes
- Give authorized users a folder picker, scan status, manual refresh, persistent primary upload location and creation of subdirectories on writable mounts.
- Apply an immutable read-only policy to protected trees, including their children. Support incremental refresh while transfers settle.
- Restore account-scoped collection folders and relationships, with optimistic concurrency and explicit confirmation.
- Support local and remote playback, progress and upload of supported audio. Preserve old account data, media files and library identity. External catalogs stay opt-in.
