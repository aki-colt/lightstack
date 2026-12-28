# Library management acceptance on Apple silicon

Use an isolated account, SQLite files and media under the development directory. Never operate on a live library. Exercise the same mounted HTTP handler that the Web client uses.

| ID | Scenario | Required outcome |
|---|---|---|
| F1 | Create empty, rename, nest and link to a second parent | Persist across restart, reject cycles and duplicate links |
| F2 | Save from two stale clients after a folder rename | Reject obsolete edits, never recreate the old folder |
| F3 | Remove one membership, move an entry and delete an empty folder | Other links, physical media and other accounts survive |
| S1 | Add, replace, detach, reattach and restart with multiple roots | Restore versions, bookmarks and memberships without deleting bytes |
| S2 | Select a primary upload destination, edit unrelated roots | Preserve the default, reject offline or read-only writes |
| S3 | Enter an authorized mount, create a directory, navigate up | Reject traversal, symlinks, stale selections and unauthorized users |
| S4 | Check scan status and refresh manually during a transfer | Skip temporary files, wait for stability and reuse unchanged records |
| S5 | Start on a protected import tree and writable storage | Show settings and uploads only to the manager, keep public catalogs disabled |
| L1 | Browse indexed original paths, including two same-named folders in different mounts | No absolute host paths or unindexed files |
| L2 | Edit title, creator, alias, summary, year and tags | Search reflects the edit, survives restart, rejects unauthorized or stale edits |
| M1 | Upload and reopen audio, video, books and comics | Correct type, selected destination, progress and private favorites |
| M2 | Pause, seek, resume, revoke and replay stale writes | Current session wins, other accounts isolated |
| W1 | Use the mounted browser and narrow layout | Real controls for settings, folders and collections |
| G1 | Recheck remaining legacy operations | Explicit gaps for covers, chapter/series, original-directory and source parity |

## M1 verification scope

Use the packaged arm64 server on loopback with an isolated state file, a separate media folder, a read-only watch grant, a writable storage grant and a test manager with upload access. Mount at `/lightstack/`. Use temporary synthetic files only.

- Chromium at 1280 × 800 exercised sign-in, a new empty collection, rename, delete confirmation, browsing an indexed audio folder, editing a title, immediate refresh, the mount picker, creating a subdirectory and uploading a second WAV. At 390 × 810 check the collection and scan controls wrap and stay reachable.
- For playback, open a 12-second silent PCM WAV, play, pause after about two seconds, save and return, then reopen. Check that the progress reappears and the stream responds with HTTP 206.
- Run the Go regression suite, vet, and race checks on app, media, store and transport. SQLite upgrade and reopen use disposable databases. Verify other SQL engines separately. The browser check does not exercise every codec, the native sound output, all upload formats or a production proxy.
- No external catalog access is needed. Separate follow-up work remains for manual cover management and series editing.

## Writable watch checks

Configure three temporary sibling folders as separate `-watch-storage` grants and retain the small fixed profile. No external service or production file is required.

1. Sign in through the mounted Web app. Check that the first snapshot already lists all three destinations before the ordinary files are indexed. Add a new text file after startup, a partial file and a link outside the grant. After two scheduled passes, refresh the library without triggering a manual scan. Only the complete eligible files should appear.
2. Select each destination in the upload screen. In the isolated arm64 browser run the server accepted a silent WAV, UTF-8 TXT, two PNG pages as one comic, a silent H.264 MP4, a text EPUB and a single PNG. Check both the resulting item types and object counts under the selected roots. A live-style browser WebM recording was rejected. WebM imports require a bounded container and duration as described in the movie format proposal.
3. Run `go test -race -count=8 ./internal/app -run TestWatchStorage`. Test a named watch with saved progress, a restart without synchronous enumeration, recovered receipts and overlapping upload/refresh. This exercises the same scope prefix with a synthetic library, not the live profile.
4. Production cutover checks remain separate. Verify exact alias spelling, original account, progress, the service account's actual write grants and remote copy behavior on the target filesystem.

## Physical media acceptance

Use sibling directories, a disposable database and the mounted Web app. Never run these write tests against a user's library.

- With three writable watches and both permissions, select a text file before selecting a destination. Create two levels of Chinese directories in the picker. Keep its original case and extension. Enter a creator, two labels and two collections. Verify the bytes in the selected directory, a single work ID and two account memberships.
- Retry with different bytes at the same name. Expect a conflict and unchanged contents. Rename the file, then move it with the narrow UI into another root on the same filesystem. Check the original location is empty and the destination has the same bytes. Check shared artwork, metadata and both memberships after the move.
- Exercise file drop, a local folder containing media and non-media, a silent MP4, a WAV and a CBZ built from two pages. Check unmodified originals byte for byte, archive integrity and preservation of subdirectories. Hidden legacy receipts are checked separately in Go.
- Test restart, stale identities, paths escaping the grant, a directory link, an occupied target, moving a folder and uploading identical bytes again at a freed path. Confirm progress, membership isolation and metadata. Exact tag combinations must filter across roots. Unmatched watch entries remain in the physical view.
- Scope of acceptance is an isolated arm64 macOS server, SQLite and Chromium. Tests use actual local filesystem calls and HTTP. They do not measure throughput on an external drive or verify production SMB or OS access controls.
