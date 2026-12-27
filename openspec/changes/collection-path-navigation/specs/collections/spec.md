## ADDED Requirements

### Requirement: Navigate by collection path
The client SHALL let users activate any ancestor in the current collection path or return to all collections in one action.

#### Scenario: Jump through a shared collection
- **WHEN** a user opens a folder through its second parent and selects an earlier ancestor
- **THEN** the client keeps that exact prefix of folder IDs and clears the previous folder's transient controls
- **AND** no membership changes are sent

#### Scenario: Narrow display
- **WHEN** the path exceeds the visible row
- **THEN** the root and ancestors remain operable and the current folder remains visually distinct without an extra back button
