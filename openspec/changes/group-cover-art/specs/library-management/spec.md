## ADDED Requirements

### Requirement: Cover grouping
Library work views SHALL group a referenced, otherwise uncurated image with its parent without removing the file from the underlying snapshot.

#### Scenario: An automatically recognized image is used as artwork
- **WHEN** a video references the image as its cover
- **THEN** the work view omits the duplicate card and the image does not increment the unorganized count
- **AND** original directory listing and thumbnail lookup retain the image

#### Scenario: An independent work
- **WHEN** an image is separately edited, saved to a collection or no longer referenced
- **THEN** cover grouping does not suppress its own work entry
