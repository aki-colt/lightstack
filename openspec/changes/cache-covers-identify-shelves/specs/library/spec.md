## ADDED Requirements
### Requirement: Session cover cache
Clients SHALL reuse bounded decoded covers within a library session.
#### Scenario: Return to a page
- **WHEN** a mounted cover has already been decoded
- **THEN** show it immediately without another request until refresh, eviction, replacement or session change

### Requirement: Collection identity
Users SHALL be able to create and rename collections to identical names even under one parent.
#### Scenario: Same title
- **WHEN** editing, choosing or removing one of two identically named folders
- **THEN** use its own ID, show distinguishable labels and preserve all other relations
#### Scenario: Upgrade
- **WHEN** opening a database from the previous schema
- **THEN** retain all existing folders, parent links, memberships and revisions
