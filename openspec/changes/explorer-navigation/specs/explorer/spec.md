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

### Requirement: Direct manipulation and collections
The client SHALL separate physical moves from virtual collection membership.

#### Scenario: Expand and drag
- **WHEN** a user expands a storage tree node
- **THEN** only its child folders load, without changing the current list, and a drop on a different valid folder uses a stamped move without overwrite

#### Scenario: Organize favorites
- **WHEN** a user drops a saved work on a collection
- **THEN** create only an additional membership and preserve existing ones, expose metadata and removal via context menus, and keep collections as browsable media shelves

#### Scenario: Command parity
- **WHEN** using a keyboard, mouse or touch screen
- **THEN** the same scoped commands are available by keyboard menu, right click or overflow
