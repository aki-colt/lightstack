# One-time transfer utilities

These tools are for private transfers of existing data. New installations can skip this section.

Use the offline commands below on private, isolated copies only. Never run either installation against the other's writable directories. The inventory, snapshot and media must correspond to the same frozen revision. Keep both JSON files outside the media tree. Do not copy provider credentials or sessions.

```sh
./server inventory -media ./frozen -out ./index.json
./server migrate -media ./copy -legacy ./record.json -inventory ./index.json -account viewer -state ./new.db
```

1. Generate the inventory on a read-only Linux snapshot preserving the original inodes and timestamps. For a secondary root, pass the old namespace, e.g. `-prefix @NAS/mount/books`. A regular file copy alone cannot recover lost inode identities. The inventory includes supported indexed files only.
2. Use a separate media copy with identical relative paths for the second command. For offline desktop use `-account 本机`. Each JSON input is limited to 64 MiB. The preview creates no profile. Review `Skipped` and the grouped `Omitted` counters. `Items` counts verified editions and `Folders` counts folder links. Metadata is shared. Marks and links belong to the specified account.
3. Repeat the migration command with `-apply <Fingerprint>` using the exact preview value. Only add `-allow-partial` if you accept every omission. Existing databases and journal files block publication. This importer targets a new SQLite profile only. On Unix the target filesystem must support hard links.
4. Start the new binary with the same `-media ./copy -state ./new.db`. Compare metadata, folders, named bookmarks and resume positions. To roll back, stop the preview and restart the previous installation against its untouched data. Retain the new database and copy for later use. Changes do not sync across profiles.

This stage handles one root per profile. Nested folders become slash-separated paths and direct favorites go to ★. Video seconds become milliseconds. TXT and compatible EPUB anchors select the containing reader page. CBZ marks follow the archive member. Unmatched records, prior history, completion flags, external links, jobs, cover files and multi-file albums have no full equivalent yet. Keep the original snapshot.
