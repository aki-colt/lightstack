## ADDED Requirements

### Requirement: Linux playback dependencies
The Debian Client package SHALL request the GStreamer runtime and H.264/AAC decoding plugins. The Server SHALL remain independent of the playback stack.

#### Scenario: Decoder failure
- **WHEN** the Linux video backend reports an identifiable missing decoder
- **THEN** the user sees codec-specific guidance without raw URLs, paths or session details.

#### Scenario: Unclassified failure
- **WHEN** a failure cannot be attributed to a specific codec
- **THEN** the player avoids claiming a definitive codec diagnosis.
