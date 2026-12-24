## ADDED Requirements

### Requirement: Preserve result identities
Discovery SHALL sort and filter a source page locally without changing the order used to select a result on the server.

#### Scenario: Choose a reordered work
- **WHEN** a user filters a page by subject, changes its sort order and previews the first displayed image
- **THEN** the request references the original source page, position and image ID

#### Scenario: Missing subjects
- **WHEN** a source returns no subjects for a page
- **THEN** no invented subjects are shown and all rows remain available in the default order
