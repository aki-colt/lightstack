## ADDED Requirements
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
