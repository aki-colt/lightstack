## 1. Movie formats

- [x] 1.1 Characterize valid and malformed movie containers with failing tests.
- [x] 1.2 Implement bounded container checks, scan, upload, MIME and picker support.
- [x] 1.3 Verify generated silent samples through upload, recovery and range responses.
- [x] 1.4 Reject competing headers and sample tables, then verify protection checks and recovery with silent AAC tracks in MP4, M4V and MOV.

Run `LIGHTSTACK_TEST_MOVIES=1 go test -count=1 -run TestGeneratedMovieFormats -v ./internal/media` with FFmpeg on PATH. The test generates two-second silent clips with libvpx-vp9 and libx264, logs into a loopback server and checks upload, a named bookmark, SQLite recovery and authenticated byte ranges. This does not test the platform decoder.
