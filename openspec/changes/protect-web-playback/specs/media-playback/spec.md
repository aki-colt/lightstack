## ADDED Requirements

### Requirement: Preserve the page when a known audio track can terminate playback
A Windows Web client SHALL avoid initializing the affected decoder when a supported MP4 reports the known risky audio layout, and SHALL explain why audio is unavailable.

#### Scenario: Seek the fallback stream
- **WHEN** the player requests a range of a video-only stream
- **THEN** it sees the same byte offsets with only audio track types masked and an independent validator
- **AND** the original media remains unchanged, guarded by the same authentication and revocation policy

#### Scenario: Inapplicable fallback
- **WHEN** a requested video-only representation cannot be safely constructed
- **THEN** the server declines the request without serving the original audio
- **AND** ordinary playback keeps its existing representation
