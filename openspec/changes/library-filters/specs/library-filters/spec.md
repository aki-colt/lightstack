## ADDED Requirements

### Requirement: Search the displayed library

The library SHALL match case-insensitive keywords in title, alias, author or tags. It SHALL combine search with an optional exact tag and media type, without applying the criteria to favorites or contacting providers.

#### Scenario: Combined filters

- **WHEN** a reader searches an author, selects a media type and enters a tag
- **THEN** only items matching all three appear and the tag must match a complete label, including any internal spaces.

#### Scenario: Partial metadata

- **WHEN** keyword or tag matching is active and eligible works have deferred descriptions
- **THEN** the view warns that omitted metadata may affect results and does not request additional records automatically.

### Requirement: Navigate a bounded list

The resource library SHALL default to source order and offer stable ascending and descending title and year order without rewriting the snapshot. Only the current page of rows SHALL be constructed.

#### Scenario: Sort or refine a large list

- **WHEN** a user changes criteria from a later page
- **THEN** the first page of the refined results appears, missing years stay last in either year direction, and clearing the filters restores the original order.

#### Scenario: Navigate a small display

- **WHEN** the resource library opens at a narrow width
- **THEN** search is immediately available and secondary controls are collapsed until the user expands them.
