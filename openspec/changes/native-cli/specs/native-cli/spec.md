## ADDED Requirements

### Requirement: Command access
The CLI SHALL offer documented help, version and JSON output, use authenticated HTTP for remote actions and a shared application for explicit offline profiles.

#### Scenario: Remote action
- **WHEN** a viewer sends an unauthorized edit
- **THEN** the server refuses it and the CLI returns a nonzero exit without printing credentials.

#### Scenario: Offline concurrency
- **WHEN** another application owns the SQLite profile
- **THEN** the second opener fails before modifying the library.

### Requirement: Component selection
The distribution SHALL include the CLI with Client and exclude it from Server-only.

#### Scenario: Offline desktop
- **WHEN** a user installs the desktop selection without server or network
- **THEN** local media, playback, editing, collections and progress remain available without credentials and no persistent server starts.

#### Scenario: Remote desktop
- **WHEN** a desktop user supplies a remote server address
- **THEN** sign-in is scoped to that instance and no local service is required.

#### Scenario: Server only
- **WHEN** the server selection starts without a display
- **THEN** it serves the bundled browser client without installing the desktop or CLI and without loading MyGo.
