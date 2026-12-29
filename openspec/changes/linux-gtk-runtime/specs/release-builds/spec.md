## ADDED Requirements

### Requirement: Native Linux window dependencies
The Client DEB SHALL depend on libgtk-4-1 version 4.14 or later. Native windows SHALL NOT require WebKitGTK. Server installation SHALL remain independent of GTK and GStreamer.

#### Scenario: Clean Client install
- **WHEN** APT installs the Client without recommended packages
- **THEN** GTK 4.14 or later and its shared library are installed before any diagnostic packages.

#### Scenario: Clean Server install
- **WHEN** only the Server is installed into the minimal Ubuntu container
- **THEN** no GTK, WebKitGTK or GStreamer runtime is installed.
