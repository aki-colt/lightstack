## ADDED Requirements

### Requirement: Offline author validation

The server SHALL support a standalone `-check-extensions <dir>` command without media, application state, credentials, network access or extension execution. It SHALL read only the four supported package files under a local directory with host size and regular-file constraints.

#### Scenario: Check an author directory

- **WHEN** an author supplies a complete collection, discovery or palette contribution, alone or in combination
- **THEN** the command prints each accepted version and capability, exits successfully and leaves the directory unchanged.

#### Scenario: Reject invalid input

- **WHEN** a recognized file is a link, a non-regular file, empty, oversized or incompatible, or when no contribution exists
- **THEN** the command exits unsuccessfully with an English diagnostic naming the affected input.

### Requirement: Compatibility and pairing

The validator SHALL share strict manifest parsing, compare collection and discovery releases with embedded versions, and check optional logic for the declared digest, ABI and valid WebAssembly instructions without instantiation.

#### Scenario: Incomplete logic package

- **WHEN** logic is unpaired, undeclared, incompatible or has an incorrect digest
- **THEN** the command identifies the affected file and the failed check without running the module.

#### Scenario: Runtime behavior remains untested

- **WHEN** a statically valid module would trap if called
- **THEN** the command accepts its structure and reports that validation was static, leaving the activation probe to the host.
