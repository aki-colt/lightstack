## ADDED Requirements

### Requirement: Operator scoped folder selection
The service SHALL expose only authorized media trees to explicitly selected managers and reject traversal, links, overlapping selections and stale edits.

#### Scenario: Browse and change scan roots
- **WHEN** a manager chooses two disjoint directories under approved mounts
- **THEN** their media appear alongside the primary library with independent identities and only writable selections appear as extra upload targets to authorized uploaders

#### Scenario: Remove a scan root
- **WHEN** a manager removes a directory and later re-adds it
- **THEN** its media disappear and return with the same progress and memberships without deleting any physical file

#### Scenario: Revoked or unavailable mount
- **WHEN** a saved directory is no longer available on startup
- **THEN** primary media remain accessible and no writes redirect to a different directory

#### Scenario: Another disk replaces an existing path
- **WHEN** a server restarts with a different directory at a previously writable location
- **THEN** its stored grant remains offline until a manager explicitly replaces the selection
