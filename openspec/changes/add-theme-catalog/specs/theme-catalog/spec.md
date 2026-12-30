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

### Requirement: Readable component templates
The host SHALL resolve local font families, validated foreground pairs, decorative library scenery and bounded card metrics through shared reactive styles.

#### Scenario: Hot switch while inspecting a work
- **WHEN** a reader switches from a skin with a trailing cover and display type to the built-in appearance
- **THEN** the open details remain and the original cover placement, type and colors return

#### Scenario: Unreadable override
- **WHEN** a package requests an external font URL, a hidden title or low contrast muted text
- **THEN** the host rejects the package before activation

### Requirement: Live semantic controls
The host SHALL apply validated role styles, state colors and optional icons to shared native and WASM controls without rebuilding editors or replacing host actions.

#### Scenario: Preserve an ongoing interaction
- **WHEN** a theme changes during search, directory navigation or upload preparation
- **THEN** focus on a mounted editor, query, location and pending selections survive and missing overrides inherit host defaults

#### Scenario: Reject unsafe customization
- **WHEN** a package requests an unknown role, appearance, asset slot, external font or unsafe dimension
- **THEN** installation fails without changing the active theme

### Requirement: Scoped visual resources
The host SHALL resolve versioned resources by type, role, page and stable component ID, then apply state paints without changing commands, labels or editor lifetime.

#### Scenario: Neighbor isolation
- **WHEN** a theme derives a style for nav.settings and changes the library search layout
- **THEN** nav.refresh and other pages keep their own inherited defaults, and switching themes retains text and keyboard focus

#### Scenario: Safe parts
- **WHEN** a package contains an invalid template, cycle, missing resource, unsupported version or untrusted image
- **THEN** the host rejects it before changing device settings
