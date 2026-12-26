## ADDED Requirements
### Requirement: Organize physical media
A manager SHALL be able to browse real authorized folders, create subfolders, move and rename files and folders without overwriting existing entries or escaping a grant.

#### Scenario: An existing file is selected as a destination
- **WHEN** another file has the same name
- **THEN** the original is untouched and the client can select a different name

### Requirement: File first upload
An uploader SHALL be able to pick media before choosing a writable physical destination and publish it by its original name. Metadata and favorites SHALL be optional.

#### Scenario: An upload completes
- **WHEN** a single supported file is uploaded to an authorized child directory
- **THEN** the mounted share exposes the same bytes and name and the work is readable in the library

### Requirement: Separate physical and virtual browsing
The original directory SHALL show actual disk entries while the library and favorites SHALL present works with available metadata.

#### Scenario: A file has no useful match
- **WHEN** a watch discovers an unorganized file
- **THEN** it remains reachable in its physical directory without forcing an automatic catalog card
