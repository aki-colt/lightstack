## 1. Collection totals
- [x] 1.1 Cover nested, shared and same-name collections and changing membership
- [x] 1.2 Count distinct work IDs per reachable folder in the account snapshot
- [x] 1.3 Distinguish inclusive totals from direct works in the UI
- [x] 1.4 Exercise the Web entry point and run regression tests

## Verification

- SQLite and MyGo regression tests cover duplicate placements, shared children, moves, removals and an otherwise empty parent.
- Chromium at 1280×800 and 390×820 showed 3 works in the parent and 2 and 3 in its children. The shared grandchild contained one work. The test used the packaged server and Web client with an isolated account and database.
- The full Go suite, vet and race tests for desktop, app, media, store and transport passed on macOS arm64.
