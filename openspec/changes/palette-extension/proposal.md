## Why

A library operator should be able to publish a recognizable theme without installing code on each client.

## What Changes

- Accept an optional versioned theme.json through the existing extension watcher. Only grant colors for the background, surface and accent.
- The device chooses whether to use the published palette. Its light or dark appearance remains independent.

## Impact

No scripts, remote assets, network access or database changes. Use host text colors and reject unreadable contrast before activation and at the client boundary.
