## ADDED Requirements

### Requirement: External subtitle selection
A video SHALL expose bounded adjacent ASS and WebVTT tracks through the authenticated media contract. Selection SHALL persist per account and video without changing playback ownership.

#### Scenario: Discovery and choice
- **WHEN** an indexed video has an exact or language-suffixed track
- **THEN** automatic mode prefers a matching ASS, and the viewer can select another same-directory track or turn subtitles off.

#### Scenario: Boundary
- **WHEN** a caller supplies a path, unknown ID, link or invalid track
- **THEN** no file bytes are exposed and the prior preference survives.

#### Scenario: Playback
- **WHEN** a viewer pauses or seeks a video
- **THEN** styled subtitles follow the decoder clock including simultaneous cues and exclusive end times, and unsupported formatting is disclosed.

#### Scenario: Scrub with a hover timestamp
- **WHEN** the viewer drags the timeline to another cue
- **THEN** the old hover timestamp disappears and the playback timer shows the scrub position.
