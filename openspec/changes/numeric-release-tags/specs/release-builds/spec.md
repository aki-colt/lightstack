## ADDED Requirements

### Requirement: Numeric release tags
The release workflow SHALL accept a semantic version with or without a leading v and preserve its spelling in the release and build metadata.

#### Scenario: First numeric tag
- **WHEN** the owner pushes the tag 0.0.1
- **THEN** the same six native builds and checksum checks apply before publication, and the DEB and PKG versions retain all three digits.
