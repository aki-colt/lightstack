## ADDED Requirements

### Requirement: Explicit mount

The service SHALL expose UI assets, authenticated commands and video exclusively at the chosen mount. The client SHALL reject ambiguous traversal, encoded path segments and URL credentials before connecting.

#### Scenario: Serve a nested path

- **WHEN** a client signs in at /apps/library/
- **THEN** it can play a video by range, the cookie is scoped to /apps/library/ and /api/v1/action is not available at the root

#### Scenario: Reject ambiguous addresses

- **WHEN** the server or remote client receives dot segments, repeated slashes, escapes, query or fragment markers
- **THEN** it refuses the address before accepting requests or sending credentials
