## Why

The portable library needs a reversible way to read legacy user state. Legacy state uses inode-based file versions and chapter anchors. A copied file has a new inode and may have a different path.

## What Changes

- Generate a private inventory on a frozen Linux source filesystem that retains original inodes. Never consult provider credentials, runtime jobs or other state files.
- Preview a bounded record.json snapshot against an isolated media copy, then create a fresh SQLite profile only on explicit approval. Preserve both installations for rollback.
- Map supported metadata, collections, progress and named marks for one account. Report omissions before publishing. Do not infer identity by title or ordinal.

## Impact

New offline server subcommands and an additive table for version-specific editorial metadata. No changes to the legacy application or its data. Native desktop and headless server use the same profile format.
