## Why

Remote and local libraries need a common catalog search page without leaking files or granting provider code access to the desktop.

## What Changes

- Add two reviewed, built-in Lua metadata adapters for Open Library and Crossref. The operator permits each provider explicitly. Accounts opt in separately.
- Render a declarative discovery page using a fixed host widget. The host owns the page, selection, networking, validation and storage. Lua handles source-specific data and has no UI privileges.
- Run a bounded search across enabled sources or an explicit subset, with separate results, inline details, pagination and errors.

## Impact

A new SQL preference and command projections for desktop, headless and browser. No external runtime code loading, site sign-in, downloads or media requests.
