## ADDED Requirements

### Requirement: Source grants

External searches SHALL be disabled until both operator and account grant access. The service SHALL reject unoffered sources and validate selections before any provider receives a query.

#### Scenario: Explicit settings

- **WHEN** an operator supplies named providers with repeatable `-source openlibrary -source crossref`
- **THEN** the account can turn them on or off individually or together. Preferences survive restart, only for this account in this library.

### Requirement: Host-rendered discovery

The host SHALL expose an approved manifest page through one built-in MyGo widget. A provider SHALL receive neither native nor UI extension privileges. Lua SHALL operate only on bounded, explicitly supplied data. Remote replies SHALL contain plain projections.

#### Scenario: Search and inspect

- **WHEN** a signed-in user submits a query with no subset
- **THEN** the Go service searches each enabled catalog concurrently. The user can switch between independent outcomes, open metadata details and go to another page.

#### Scenario: Limit network activity

- **WHEN** the user selects one catalog or one catalog fails
- **THEN** only explicitly selected enabled catalogs are queried. Failures are isolated. Only fixed HTTPS endpoints may be used, with time, size, concurrency and rate limits. No automatic retries or media downloads occur.

#### Scenario: Explicit original page link

- **WHEN** a result has a canonical work or DOI link and the user chooses to open it
- **THEN** the client independently validates the exact HTTPS URL and opens it externally. The browser sends no referrer and grants no opener. Invalid addresses provide no action.
