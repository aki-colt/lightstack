## ADDED Requirements

### Requirement: Explicit native target
The desktop client SHALL inspect a target without credentials before switching and scope device secrets by verified identity and address.

#### Scenario: Server replaced
- **WHEN** a mounted server returns a different identity or incompatible protocol
- **THEN** the client stops before the next credential-bearing operation and offers a new connection check or local access

#### Scenario: Return to local
- **WHEN** a user leaves a remote library for the local library
- **THEN** the client discards previous results, keeps server-owned tasks on that server and opens the local profile without a restart
