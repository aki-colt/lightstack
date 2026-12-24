## ADDED Requirements

### Requirement: Source-supplied subject labels

A result SHALL expose only labels supplied by the existing search response. The host SHALL accept flat arrays of strings chosen by the reviewed adapter. A missing, empty or malformed field SHALL NOT remove or reorder an otherwise valid result.

#### Scenario: Supplied labels

- **WHEN** a provider returns classifications or subjects for a hit
- **THEN** the host keeps the first spelling in source order, collapses whitespace and removes duplicate labels case-insensitively.

#### Scenario: Absent labels

- **WHEN** a subject array is empty or absent
- **THEN** Tags stays empty without inferring labels from the title, creator or publisher.

### Requirement: Bounded projection

The host SHALL inspect at most 32 entries in each of two selected arrays. It SHALL retain at most 12 complete labels per hit and at most 768 UTF-8 bytes including separators. Each label SHALL occupy at most 64 code points after whitespace normalization. Invalid, nested, ambiguous or control-bearing values SHALL be skipped.

#### Scenario: Malformed metadata

- **WHEN** a value is nested, too long or contains controls, bidi controls or tag delimiters
- **THEN** the host omits the entire value without manufacturing a partial label or granting any new Lua capability.

#### Scenario: Cached selection

- **WHEN** clients filter results with or without tags
- **THEN** the server retains the original result position and the existing user, query, page, image identifier and expiry checks.
