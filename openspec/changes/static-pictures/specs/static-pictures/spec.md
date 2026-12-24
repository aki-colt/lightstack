## ADDED Requirements

### Requirement: Static image pipeline

The host SHALL support static WebP and GIF alongside JPEG and PNG as standalone images and ordered comic pages while retaining existing size and pixel limits.

#### Scenario: Mixed media

- **WHEN** a user scans images, uploads a picture or combines supported images as a comic
- **THEN** the reader shows the original static pixels and the selected order survives publication.

#### Scenario: An existing comic gains visible pages

- **WHEN** a scanned comic contains previously ignored WebP or GIF pages
- **THEN** the changed page layout gets a separate version identity. Comics containing only JPEG and PNG retain their existing IDs.

### Requirement: Bounded decoding

The host SHALL reject animated GIF and WebP, mismatched extensions, oversized images and undecodable payloads without silently retaining a first frame.

#### Scenario: Unsupported motion

- **WHEN** an uploaded image or a page of an uploaded comic contains animation
- **THEN** the upload fails before publication and the library remains unchanged.

#### Scenario: Reader validation

- **WHEN** a remote reader receives an animated GIF or WebP
- **THEN** the reader refuses to display a static preview.
