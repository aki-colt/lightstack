## ADDED Requirements

### Requirement: Direct playback control
The player SHALL accept keyboard and pointer commands and keep confirmed resume state.

#### Scenario: Playback
- **WHEN** a viewer presses Space or K or clicks the picture
- **THEN** playback toggles, and the left and right arrows seek within bounds without intercepting text entry

#### Scenario: Scrubbing
- **WHEN** a viewer drags across the timeline
- **THEN** show the target and seek once upon release, with cancelled gestures discarded and saves gated by decoder confirmation

#### Scenario: Keyboard navigation
- **WHEN** the transport is active
- **THEN** Left and Right move five seconds, J and L move ten, and 0 through 9 seek to tenths of the duration
