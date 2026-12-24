## ADDED Requirements

### Requirement: Independent modes
The server SHALL serve authenticated API and Web assets without any graphical runtime. The shared MyGo client SHALL support a local library and a remote server.

#### Scenario: Serve a private library
- **WHEN** a signed-in client requests a valid byte range for an indexed video
- **THEN** it receives only the requested bytes with status 206. Anonymous requests and unindexed paths fail.

#### Scenario: Read locally
- **WHEN** the server is offline and a desktop user opens a UTF-8 book
- **THEN** local reading and saved positions remain independent of other servers

### Requirement: Portable progress and favorites
The owner SHALL keep progress and membership state per principal in SQLite, PostgreSQL and MariaDB.

#### Scenario: Take over playback
- **WHEN** another device claims the same resource and explicitly rewinds
- **THEN** stale positions and duplicate sequence numbers cannot overwrite the new progress

#### Scenario: Remove one membership
- **WHEN** the user confirms an active membership under the same extension revision
- **THEN** only that membership disappears, including across restart. Other folders and the original media remain intact.

### Requirement: Bounded extension updates
The host SHALL validate extension upgrades and keep the last usable version available on failure.

#### Scenario: Reject and recover
- **WHEN** an update has an invalid manifest or an isolated module fails
- **THEN** the host can continue serving media and restore the previous extension without changing library files
