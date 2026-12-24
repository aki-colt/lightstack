## ADDED Requirements

### Requirement: Device theme
The client SHALL apply appearance locally for the active account and instance.

#### Scenario: Reader selects dark mode
- **WHEN** a signed-in reader changes the theme to dark and reopens the same client
- **THEN** the library and settings render with the dark palette without changing another device's preferences

#### Scenario: Invalid stored value
- **WHEN** a stored appearance value is not a supported choice
- **THEN** the client uses the system appearance
