## Why

Provide a supported terminal entry point for automation and make a network service optional for people managing a local library.

## What Changes

- Add a native lightstack command, structured output and shared client projections.
- Let operators install the CLI with either or both optional runtime components.
- Preserve server flags, standalone desktop and database schema.

## Impact

Changes packaging and profile ownership across native processes. No new network endpoint, authentication protocol or Web dependency.
