## ADDED Requirements

### Requirement: Nonempty account passwords
The service SHALL accept nonempty account passwords without a minimum byte count, preserve exact input and reject invalid account configuration.

#### Scenario: An account has a one-character password
- **WHEN** the server starts and the user logs in with the configured password
- **THEN** the user can request a regular or remembered session and renew across restart

#### Scenario: An account has an empty password
- **WHEN** an operator supplies that account at startup
- **THEN** startup fails without printing credentials

### Requirement: Protected account records
The service SHALL support offline provisioning with a random salt, Argon2id verifier and independent signing key. Existing string credentials SHALL remain compatible with existing device cookies.

#### Scenario: A password is replaced
- **WHEN** a remembered device from the previous credential requests renewal
- **THEN** renewal fails and no new session is created

#### Scenario: Malformed configuration
- **WHEN** a record is incomplete or has an unsupported version
- **THEN** startup fails without treating the record as a password
