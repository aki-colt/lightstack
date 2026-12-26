## ADDED Requirements

### Requirement: Manage storage without moving files
The server SHALL enforce operator grants when browsing, adding, replacing or removing scan directories and setting the default upload destination.

#### Scenario: An administrator removes a tree
- **WHEN** a current scan selection is saved without a formerly selected path
- **THEN** indexing stops for that path without deleting its media, saved progress or memberships and a stale save is rejected

#### Scenario: A user selects a read-only import tree
- **WHEN** a request attempts to create a subdirectory or enable uploads anywhere under that tree
- **THEN** the service rejects the request without writing to that tree

### Requirement: Observe ongoing imports
The service SHALL expose per-directory scan state and refresh protected imports without traversing links or unrelated locations.

#### Scenario: A transfer completes
- **WHEN** a non-temporary file is stable over two checks at least a minute apart
- **THEN** the item becomes available and unchanged items are reused on subsequent refreshes

### Requirement: Organize private collections
The client and server SHALL support persistent empty folders, nested links, renaming, moving and safe removal for one account.

#### Scenario: A folder has multiple parents
- **WHEN** a user removes one parent link
- **THEN** other links and the physical media remain intact and cycles are rejected

### Requirement: Manage audio and video
The library SHALL recognize supported audio and video and allow explicit uploads, playback and position recovery on supported devices.

#### Scenario: A user resumes playback
- **WHEN** the current account returns to a playable item with saved progress
- **THEN** the client can resume at that position without exposing the underlying server path


### Requirement: Browse and correct catalog entries
The client SHALL display indexed logical folders and allow authorized catalog edits without modifying the original files.

#### Scenario: An editor changes a title
- **WHEN** an uploader or manager saves a new title with the current revision
- **THEN** searches and subsequent sessions show the new title and an older edit is rejected

#### Scenario: A user opens the original directory view
- **WHEN** a signed-in reader browses a logical directory
- **THEN** only indexed items and their logical parent folders are visible and the host path stays private
