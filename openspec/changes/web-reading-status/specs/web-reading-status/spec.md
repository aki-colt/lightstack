## ADDED Requirements

### Requirement: Browser fallback and reading status
The browser SHALL render the same view through available MyGo backends and SHALL expose the active reader position and plain text to the accessibility tree.

#### Scenario: Software rendering
- **WHEN** WebGL2 is unavailable but the 2D context works
- **THEN** a reader can open a book and navigate to another page in the same client

#### Scenario: Missing resources
- **WHEN** a required browser resource fails to load
- **THEN** a visible description and keyboard-accessible retry remain on the configured service path

#### Scenario: Reader cleanup
- **WHEN** the current page changes or the reader closes
- **THEN** the browser removes the previous page's semantics and treats book text as data only
