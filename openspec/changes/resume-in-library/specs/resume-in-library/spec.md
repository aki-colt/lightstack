## ADDED Requirements

### Requirement: Private resume positions in library projections
The service SHALL expose only nonzero confirmed progress for the visible account and version. Listing a library SHALL NOT affect active writers.

#### Scenario: Rewind and refresh
- **WHEN** another device takes over a work, rewinds and saves
- **THEN** a fresh library view shows the new position and ignores rejected writes from the previous device

#### Scenario: Leave a reader
- **WHEN** an accepted page or time change is followed by returning to the library
- **THEN** the work and its collection entries show the confirmed location without reopening the work

#### Scenario: No position
- **WHEN** a reader returns to the beginning or selects an image
- **THEN** the position filter omits that work without deleting bookmarks
