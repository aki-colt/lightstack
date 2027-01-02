## ADDED Requirements

### Requirement: Visible upload progress
Clients SHALL display transfer progress based on observed bytes and await import confirmation.

#### Scenario: Mixed sizes
- **WHEN** files of different sizes are sent
- **THEN** the progress bar weights them by bytes and identifies the current file
- **AND** a completed transfer awaiting an import reply shows a verification state with cancellation available

### Requirement: Hierarchical collection picker
The upload view SHALL present a vertical collection tree and preserve selected IDs independently of the visible path.

#### Scenario: Linked collections
- **WHEN** the user expands branches and checks a linked child and an unrelated collection
- **THEN** each selected ID is included once, linked checkboxes agree, and closing a branch does not clear selection
