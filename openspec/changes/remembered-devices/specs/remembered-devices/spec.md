## ADDED Requirements

### Requirement: Explicit trusted devices

The service SHALL retain ordinary 12-hour login by default. An explicit opt-in SHALL issue a rotating refresh cookie bound to the account, library and mount, with an absolute 30-day expiry. The server SHALL store only digests of bearer secrets. Clients SHALL use HTTPS except on loopback. Web credentials SHALL be HttpOnly and SameSite Strict. Native persistence SHALL require an operating system credential store.

#### Scenario: Resume after restarting

- **WHEN** a remembered client resumes before expiry
- **THEN** the service rotates its cookie and view, cancels the previous access session and preserves the original deadline

#### Scenario: Reject an obsolete credential

- **WHEN** an authentic rotated credential is replayed, the account key changes or the deadline passes
- **THEN** the obsolete credential cannot restore access and replay invalidates the device family

### Requirement: Device control

The service SHALL expose only the current account's active remembered devices, protect management actions with a current session view, and cancel affected sessions and streams on revocation.

#### Scenario: Revoke a device

- **WHEN** an authenticated account revokes its remembered device, signs out or changes account
- **THEN** that device loses access and cannot resume, while unrelated devices remain usable

#### Scenario: Stale browser tab

- **WHEN** a previous tab submits a stale view after an account switch
- **THEN** it cannot refresh, revoke or log out the replacement session
