## ADDED Requirements

### Requirement: Bounded Lua execution
A source host SHALL bound execution across all requests, use isolated environments and leave networking outside leases.

#### Scenario: Server saturation
- **WHEN** all configured instances are busy
- **THEN** a waiting request can cancel without starting a VM

#### Scenario: Local execution
- **WHEN** two plugins request parsing in standalone mode
- **THEN** one resident VM runs them serially without carrying request globals across calls

### Requirement: Atomic source upgrades
A host SHALL publish only complete validated revisions within operator grants.

#### Scenario: In-flight request
- **WHEN** a provider changes while a request is fetching data
- **THEN** that request uses its original version and later searches use the new version without stale results

#### Scenario: Broken update
- **WHEN** a package violates the allowed grammar, identity, permission or hash contract
- **THEN** the previous active revision remains available
