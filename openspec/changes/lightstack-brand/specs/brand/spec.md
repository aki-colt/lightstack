## ADDED Requirements

### Requirement: Shared product identity
The app SHALL display the same standalone symbol on startup and in the shared header and SHALL identify the product as LightStack in titles and documentation.

#### Scenario: Mounted Web client
- **WHEN** a visitor opens a library below a URL prefix before login
- **THEN** the favicon and loading screen use the packaged local SVG under that prefix
- **AND** other files remain private

#### Scenario: Existing installation
- **WHEN** an existing client reconnects after an update
- **THEN** the protocol identity, credentials namespace and storage locations remain unchanged
