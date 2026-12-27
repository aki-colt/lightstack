## ADDED Requirements
### Requirement: Inclusive collection counts
The service SHALL count distinct saved work IDs in each collection and all descendants within the account snapshot.
#### Scenario: Indirect works only
- **WHEN** a collection has only children and grandchildren with works
- **THEN** its card and open view show the total while direct membership actions stay scoped to the current level
#### Scenario: Shared paths
- **WHEN** a work appears in multiple branches or a child has multiple parents
- **THEN** each ancestor counts that work once, independent of names, order and pagination
#### Scenario: Membership changes
- **WHEN** one placement is removed
- **THEN** ancestors still reaching the work retain it in their totals
