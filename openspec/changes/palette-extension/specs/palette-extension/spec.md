## ADDED Requirements

### Requirement: Limited theme contributions
The host SHALL accept an optional manifest with two readable palettes, while refusing code, resources, unknown fields and extra privileges.

#### Scenario: Operator upgrades a theme
- **WHEN** a signed-in client opts into a valid theme and refreshes after a newer version is published
- **THEN** the device uses the new colors without changing the configured appearance or other accounts

#### Scenario: Invalid update or rollback
- **WHEN** an update lacks contrast or a rollback marker is present
- **THEN** the invalid update preserves the last good version and rollback restores embedded colors
