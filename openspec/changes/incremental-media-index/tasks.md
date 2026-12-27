## 1. Indexing
- [x] 1.1 Test restart, rename, copy, partial files and safety boundaries
- [x] 1.2 Persist validated observations and preserve existing identifiers
- [x] 1.3 Avoid full reads of new watched videos and repeated work for unchanged files
- [x] 1.4 Reconcile watched roots concurrently with bounded resources
- [x] 1.5 Verify browser, database, performance and release bundle

## Verification
- SQLite migration and checkpoint tests retained the original scoped video ID. An unchanged pass generated no index writes. The external move, copied replacement, symlink, concurrent upload and immediate restart cases passed.
- macOS arm64, temporary SSD database, 500 silent MP4 files (784,114 bytes each). Measured 2,191,000 logical video inspection bytes for the initial parse. Unchanged, restart and rename passes read zero video bytes. A separate sparse 32 MiB per file run read 2,199,000 bytes. Timing excludes copy stabilization by advancing the test clock.
- A real macOS directory event test observed the arrival and rename of a settled sample in a nested directory. Isolated Chromium on the server subpath retained the same item on a cross-root move and displayed the new item after refresh. No production mounts used.
- Not verified on external drives or live SMB, native GUI, PostgreSQL, MariaDB or other operating systems.

- Native macOS event delivery passed with a nested external addition and rename. Compiled Windows and Linux amd64 headless servers and the shared notification tests on M1. No runtime claims for either platform.
- Confirmed the ten-minute default, a one-second test interval, negative interval rejection and settings projection.
