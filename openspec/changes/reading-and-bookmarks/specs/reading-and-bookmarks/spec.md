## ADDED Requirements

### Requirement: Durable named locations

The application SHALL create, list, rename, describe, resolve and delete individual bookmarks on a specific version of a video or book. A mark SHALL be distinct from automatic progress. Names SHALL be nonempty and contain up to 80 Unicode code points. Descriptions SHALL allow up to 500. The limit SHALL be 200 marks per account and edition.

#### Scenario: Continue on another device

- **WHEN** a reader saves a name and a description on page two and later continues to page three
- **THEN** reopening restores page three and jumping to the mark displays page two. Editing its name does not move it.

#### Scenario: Conflicting edits

- **WHEN** another device has changed or deleted the selected mark
- **THEN** stale edits, jumps and deletions fail without affecting other marks, progress or media

#### Scenario: Video location

- **WHEN** a viewer adds a mark
- **THEN** the captured time belongs to the confirmed playback clock and is checked against the indexed video duration

### Requirement: Read-only archives

The library SHALL provide bounded EPUB text and naturally sorted CBZ image pages. The reader SHALL never execute embedded scripts, dereference external resources or write archive members to disk.

#### Scenario: Open a supported archive

- **WHEN** a reader opens an EPUB with reordered chapters or a CBZ containing numbered pages
- **THEN** the displayed order follows the spine or natural file order. Reopening retains the selected position.

#### Scenario: Reject malformed content

- **WHEN** an archive is unsafe, protected, corrupt or outside supported limits
- **THEN** the application refuses unsupported content without exposing unrelated files or fetching URLs
