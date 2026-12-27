## 1. Scan telemetry
- [x] 1.1 Test JSON summaries, content-read accounting and privacy
- [x] 1.2 Implement scan start, progress, per-root outcome and completion
- [x] 1.3 Verify a real headless startup, legacy upgrade and restart in isolation

## Verification
- Isolated M1 server and SQLite, generated 784,114-byte silent MP4. Compatibility used 4,382 probe bytes and one 784,114-byte digest. Another copy added after migration used 4,382 probe bytes with no full digest. Restart reused both with zero media reads and zero row mutations.
- Tested the progress rate limiter, redaction of file names and paths, Go tests, race detector and vet.
