## ADDED Requirements

### Requirement: Public domain discovery

LightStack SHALL only offer a museum image when the official search response explicitly marks it public domain and supplies valid artwork and image identifiers.

#### Scenario: Search a page

- **WHEN** an authorized account searches the enabled museum catalog
- **THEN** the host sends a bounded public domain query, Lua projects the page, and the host returns metadata, a canonical museum link and a validated image identifier without requesting image bytes.

### Requirement: Explicit artwork retrieval

The host SHALL limit image requests to a fresh search hit for the same account, query and page. The host SHALL fetch only a fixed-size JPEG at the approved IIIF endpoint and enforce time, rate, byte, dimension and decoding limits.

#### Scenario: Missing selection

- **WHEN** a result is expired, out of range or belongs to someone else
- **THEN** no image request is made.

#### Scenario: Save an image

- **WHEN** a user explicitly requests a preview
- **THEN** no file is imported until the user separately confirms a destination and the host verifies import permission and the selected work.

#### Scenario: Unusable image

- **WHEN** the server redirects or supplies malformed, oversized or non-JPEG data
- **THEN** the action fails without following the redirect, retrying or adding an item.
