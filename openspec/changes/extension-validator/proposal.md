## Why

Authors need to catch a mismatched release, missing logic module, invalid navigation label or unreadable palette before an administrator publishes any change.

## What Changes

- Add a standalone server command to check an existing local directory without opening a library, starting a listener or invoking a worker.
- Share the runtime parsers, file bounds, embedded version baselines and scoring ABI checks.
- Report accepted versions and capabilities, or a filename and actionable diagnostic.

## Impact

The validator reads known filenames only. It never writes a package, activates a release, executes a guest, reads account configuration or contacts a service. The running host still handles live version comparisons and the activation probe.
