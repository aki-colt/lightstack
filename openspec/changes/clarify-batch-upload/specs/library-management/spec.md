## ADDED Requirements

### Requirement: Separate local media selection from storage
The upload view SHALL distinguish file selection and local batch selection from choosing an authorized destination. It SHALL require explicit confirmation before importing.

#### Scenario: Local directory
- **WHEN** a folder manager with a writable disk chooses Batch upload
- **THEN** the client selects a local directory, filters unsupported files, limits the selection to 512 media files and shows relative names for review
- **AND** the user can select a storage folder separately and upload while retaining subdirectories

#### Scenario: Restricted account
- **WHEN** the account cannot manage folders or has no disk roots
- **THEN** normal file selection remains available without the directory action

#### Scenario: Review
- **WHEN** a destination has been selected
- **THEN** the user can change it, edit optional details, or confirm import with existing conflict protection
- **AND** cancelling a replacement selection preserves the current draft
