## ADDED Requirements

### Requirement: Bounded local movies

The host SHALL scan and import supported self-contained WebM, Matroska, MOV and M4V movies using the existing authorization, single-file, 4 GiB upload and seven-day duration bounds.

#### Scenario: Scan or upload a supported movie

- **WHEN** a recognized file has a video track, local video samples and a finite positive duration
- **THEN** the host indexes the original as a video with its duration in milliseconds and can recover an uploaded copy after restart

#### Scenario: Reject unsupported containers

- **WHEN** a newly supported file is truncated, references another file, declares protected media, lacks local video samples or uses an unknown duration
- **THEN** scanning skips it and uploading fails without publication

#### Scenario: Conflicting movie headers or sample tables

- **WHEN** a MOV or M4V declares multiple movie headers, multiple time or sample-to-chunk tables, or competing chunk-offset tables of either width
- **THEN** both scan and import reject the ambiguous movie, while either a single 32-bit or a single 64-bit offset table is allowed

#### Scenario: Secondary track protection

- **WHEN** an audio entry contains protection metadata, including inside a QuickTime wave box, or uses an unknown or truncated layout
- **THEN** the host rejects the movie even if the primary video track is clear

### Requirement: Stream original movie bytes

The host SHALL preserve the existing authenticated streaming path and serve the appropriate media type.

#### Scenario: Request a byte range

- **WHEN** a reader requests part of a recognized video
- **THEN** the response uses the container media type and returns the original requested bytes with partial-content status
