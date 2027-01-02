## ADDED Requirements

### Requirement: Immersive video playback
Full-screen video SHALL occupy the viewport with its aspect ratio preserved, and controls SHALL appear over the picture without resizing it.

#### Scenario: Playback becomes idle
- **WHEN** playback continues in full screen without input for 2.5 seconds
- **THEN** the controls disappear unless the user is interacting with them
- **AND** moving the mouse, tapping, pausing or leaving full screen restores the controls

#### Scenario: Temporary touch speed
- **WHEN** a finger holds the playing picture still for 450 milliseconds
- **THEN** playback runs at 2× with an indicator
- **AND** release, cancellation or loss of playback restores the chosen rate without triggering a pause or full-screen toggle

#### Scenario: Other input
- **WHEN** the user drags the timeline, scrolls the page or holds the mouse button
- **THEN** temporary speed is not engaged
