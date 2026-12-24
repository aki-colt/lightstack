## ADDED Requirements

### Requirement: Controlled import

The host SHALL limit remote uploads to explicitly designated accounts and preconfigured storage locations. Clients SHALL send location labels, never server paths. No file SHALL be written to an existing media filename.

#### Scenario: Reader without write access

- **WHEN** an anonymous, expired, switched or read-only session attempts to upload
- **THEN** the host denies the request before accepting any file into the library

#### Scenario: Select a destination

- **WHEN** the user chooses one configured destination, a supported file or ordered image selection, metadata and folders
- **THEN** only that destination receives a new object. The library immediately displays the work with its metadata and the user's collection links.

### Requirement: Durable publication

The system SHALL bound input, validate complete media before publication and atomically commit the operation receipt with its collection relationships. It SHALL expose managed files only through validated committed records.

#### Scenario: Retried request

- **WHEN** the same account submits identical content and options under the same operation ID after losing the response
- **THEN** it receives the original identity, even after restart, without adding another work or restoring removed memberships

#### Scenario: Interrupted or conflicting publication

- **WHEN** input is invalid, an operation is canceled, a receipt conflicts or a file is replaced outside the application
- **THEN** unpublished data stays invisible, existing files and prior collections remain unchanged and no file is reattached to a different edition
