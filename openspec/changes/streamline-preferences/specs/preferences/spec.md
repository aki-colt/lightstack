## ADDED Requirements

### Requirement: Readable settings
Both clients SHALL distinguish section headings, setting labels, current values, navigation and actions. Narrow screens SHALL keep actions reachable and headings separate from controls.

#### Scenario: Choosing a value
- **WHEN** settings opens
- **THEN** language, appearance, density and order each expose one named popup with the current value
- **AND** keyboard cancellation preserves the value and selecting a language updates translated controls

#### Scenario: Managing the library
- **WHEN** a signed-in user opens settings
- **THEN** only permitted destinations appear, family actions fit their contents and collection tools and individual sources expose named switches
- **AND** a failed or blocked change retains the last confirmed value

#### Scenario: Device and account scope
- **WHEN** a user changes appearance, list density, collection order or sources
- **THEN** device choices remain local and account choices use the existing authorized API with current revisions and unrelated options preserved
