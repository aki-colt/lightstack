## ADDED Requirements
### Requirement: Watch writable storage in the background
The server SHALL support repeatable writable watch grants independently of read-only watches and synchronous storage. A watcher SHALL pin each directory without enumerating its contents during startup, restore registered uploads in the background, and publish stable external files without duplicating or deleting uploads.

#### Scenario: An existing named watch becomes writable
- **WHEN** an administrator grants upload access to the same named watch
- **THEN** the media version and progress remain associated, the destination accepts authorized uploads, and other read-only roots reject uploads

#### Scenario: A client uploads during a network copy
- **WHEN** a managed upload commits while a background pass observes another file changing
- **THEN** the uploaded item is immediately visible exactly once, links and temporary entries are skipped and the other file appears only after two stable observations a minute apart

#### Scenario: Existing configuration
- **WHEN** an operator restarts the server
- **THEN** a previously saved selection takes precedence over initial defaults and a substituted directory cannot silently redirect uploads
