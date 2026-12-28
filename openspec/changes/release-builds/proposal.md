## Why

Make the tested packaging path reproducible for contributors and for release automation.

## What Changes

Build and check each native target before collecting versioned archives, checksums and optional component installers. Keep preview builds private to workflow artifacts.

## Impact

CI uses read-only permissions. A successful version tag can publish a release with a separate write-scoped job. No automatic updates or service registration.
