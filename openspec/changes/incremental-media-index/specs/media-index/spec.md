## ADDED Requirements
### Requirement: Configurable reconciliation
The server SHALL use native directory notifications on macOS, Linux and Windows and a startup-configurable fallback interval.
#### Scenario: Idle library
- **WHEN** no interval is configured and no event or pending copy exists
- **THEN** wait ten minutes between passes and report the active interval to settings
#### Scenario: Settling a new file
- **WHEN** a filesystem event reports an addition
- **THEN** schedule a stability check independently of the fallback interval

### Requirement: Incremental watched files
The server SHALL use a persistent index for watched media without maintaining a physical directory mirror.
#### Scenario: Restart
- **WHEN** a previously checked file has unchanged identity and version
- **THEN** restore its ID on the first background pass without reading its contents
#### Scenario: External change
- **WHEN** an external client moves a file within the authorized volume
- **THEN** retain the ID on a confirmed move and distinguish copies and replacements
#### Scenario: New video
- **WHEN** an ordinary new video stabilizes
- **THEN** inspect its format without hashing the entire stream or starting a decoder
#### Scenario: Failure
- **WHEN** a volume is replaced or a directory is inaccessible
- **THEN** do not expose unverified bytes or delete user data
