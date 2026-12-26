## ADDED Requirements

### Requirement: Browse physical media
The client SHALL distinguish navigation from actions and show physical rows with icons, names and responsive detail.

#### Scenario: Desktop
- **WHEN** a user selects a row
- **THEN** single click selects, double click opens, right click offers scoped commands, F2 edits inline, Enter confirms, Escape cancels and blank list space clears selection

#### Scenario: Touch
- **WHEN** the viewport is narrow
- **THEN** one tap opens and a visible menu provides equivalent commands

#### Scenario: Destination
- **WHEN** choosing an upload or move destination
- **THEN** back, parent and clickable ancestors stay inside allowed roots and creating a folder requires explicit confirmation
