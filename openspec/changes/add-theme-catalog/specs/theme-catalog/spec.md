## ADDED Requirements

### Requirement: Opt-in theme catalog
The library SHALL fetch data only from the configured catalog in response to a client request.

#### Scenario: Explicit browse
- **WHEN** a signed-in client requests a configured catalog
- **THEN** the client can review the name, version, description and preview before installing

#### Scenario: Package changed
- **WHEN** a downloaded file does not match the reviewed identity, version or hash
- **THEN** the old device state remains unchanged

### Requirement: Device theme lifecycle
A client SHALL support explicit install, activation, default colors, upgrades, rollback and removal without editing operator extensions.

#### Scenario: Install and upgrade
- **WHEN** a user installs and enables a compatible theme and accepts an update
- **THEN** the library reflects the new theme and a rollback can restore the prior version

#### Scenario: Uninstall offline
- **WHEN** the user uninstalls an active theme without an index connection
- **THEN** the device drops its package, keeps its appearance and stops displaying the illustration

### Requirement: Semantic theme slots
The host SHALL resolve only declared, bounded bitmap slots and presentation tokens. Themes cannot replace commands or execute code.

#### Scenario: Partial skin
- **WHEN** a package contributes a library header and one icon
- **THEN** other navigation actions retain their labels and built-in presentation

#### Scenario: Invalid skin
- **WHEN** a package uses unknown slots, oversized images, arbitrary markup or out-of-range dimensions
- **THEN** installation fails before device storage changes
