## ADDED Requirements

### Requirement: Device language
The client SHALL use independent Simplified Chinese and English message files and store the chosen language on the current device.

#### Scenario: Change language
- **WHEN** a user switches language in settings
- **THEN** the login flow, navigation, family, library and media controls display localized messages and keep user titles and identifiers intact

#### Scenario: Verify catalogs
- **WHEN** a contributor adds a translation
- **THEN** tests check keys and formatting arguments against the default catalog
