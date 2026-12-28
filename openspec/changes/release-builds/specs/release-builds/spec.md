## ADDED Requirements

### Requirement: Release gate
Only a validated version tag SHALL permit publication after all six native target jobs and their package checks succeed.

#### Scenario: Manual rehearsal
- **WHEN** the workflow runs by dispatch or for a branch or pull request
- **THEN** no release or tag is created.

#### Scenario: Incomplete build
- **WHEN** a target fails or is missing
- **THEN** no public release is produced.

### Requirement: Client command registration
Client installs SHALL offer user-scoped command registration without replacing existing commands or editing shell startup files.

#### Scenario: Remove managed registration
- **WHEN** command registration is disabled or removed
- **THEN** unrelated commands, PATH entries, media, accounts and state remain untouched.
