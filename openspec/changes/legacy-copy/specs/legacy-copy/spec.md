## ADDED Requirements

### Requirement: Offline identity mapping

The operator SHALL supply a frozen inventory with relative paths, original Linux inode numbers, nanosecond modification times, file sizes and SHA-256 digests. The importer SHALL verify the target version before applying any record and never open paths obtained from legacy JSON.

#### Scenario: Preserve a known edition

- **WHEN** a record matches the verified inventory for a scanned item
- **THEN** the owner can read supported metadata, folder links, automatic progress and named marks in a new profile, including seconds converted to milliseconds and anchors resolved against exact text offsets or archive members

#### Scenario: Unavailable edition or unsupported record

- **WHEN** content differs or a record cannot be mapped
- **THEN** the preview reports omissions and normal apply refuses publication

### Requirement: Fresh profile and rollback

The command SHALL make no changes during preview. Apply SHALL require the reviewed plan fingerprint and publish only to a new file outside the media tree. It SHALL preserve the previous profile and the original media and snapshot on success or failure.

#### Scenario: Reject changed input

- **WHEN** any input changes between review and publication or the destination already exists
- **THEN** no previous data is overwritten

#### Scenario: Recover without reverse writes

- **WHEN** the operator switches back to the untouched previous profile
- **THEN** the previous records remain visible and the separately created profile can be reopened without data loss
