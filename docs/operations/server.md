# Server and storage

[Installation](install.md) · [User guide](../user/guide.md) · [Offline transfer](transfer.md)

Use a private working directory outside the repository. The examples use a fresh media folder and separate local and server databases.

## Run locally

From the package directory on Windows, create a media folder, add your own test files, then start the client.

```powershell
New-Item -ItemType Directory -Path .\Media
.\desktop.exe -media .\Media -state .\local.db
```

On Linux and macOS, run these commands from the unpacked Client directory. Replace `./Media` with an existing library folder or add media to the new folder.

```sh
mkdir -p ./Media
./desktop -media ./Media -state ./local.db
```

The client can work offline. It temporarily exposes only the selected movie to the system decoder on a random loopback port.

Switch libraries in **Settings → Switch library**. Enter the complete HTTPS service URL including its mount, choose **Check connection** and verify the instance before connecting. HTTP is allowed only on loopback. **Back to local library** reopens the initial local profile or the default one for a remote-only launch. Switching keeps any remembered device active. Choose **Sign out** to revoke it. Web clients stay on their original server.

Desktop verifies the deployment ID and API version without sending cookies before each authenticated request. TLS authenticates the host. A database copy retains the same instance ID for the same library and mount. Native credentials and device preferences are scoped by instance. Sign in once again if upgrading from an earlier desktop preview.

## Connect a browser or remote desktop

The **Access key** field takes your account password. Any nonempty password fits the policy, including one character. Spaces are significant. Use a long, unique password to reduce guessing risk. The existing 8 KiB login request limit includes the JSON fields. Password length is independent of AES key size.

For persistent service, create a private account record outside the media tree. In Bash, use an owner-only directory and a new filename. The command accepts one UTF-8 line over stdin and refuses to overwrite a file.

```bash
read -r -s -p 'New password: ' password
printf '\n'
printf '%s' "$password" | ./server create-account viewer ./viewer.json
unset password
LIGHTSTACK_ACCOUNTS="$(cat ./viewer.json)" ./server -media ./Media -state ./service.db
```

The file contains a salted Argon2id verifier and a separate random device signing key. Keep it private and reuse the same file across restarts. To change the password, create a new record and restart with it. Remembered devices for that account must sign in again. Existing JSON string accounts still work and retain their original device signatures. Protect those values as plaintext passwords.

For a temporary session, generate a unique key in PowerShell. Before starting the server, make the value of `$access` available privately to the person signing in. Use a secret manager for ongoing operation. Never commit credentials.

```powershell
$access = [guid]::NewGuid().ToString("N")
$env:LIGHTSTACK_ACCOUNTS = @{viewer = $access} | ConvertTo-Json -Compress
try {
    .\server.exe -media .\Media -state .\service.db
} finally {
    Remove-Item Env:LIGHTSTACK_ACCOUNTS
}
```

Open [the Web client](http://127.0.0.1:8174/) or run `.\desktop.exe -server http://127.0.0.1:8174`. On desktop, check the displayed service address and instance ID and select **Connect**. Enter `viewer` and the generated key. Ordinary sessions expire after 12 hours or a server restart. Each configured account can read the entire configured directory. Progress, collections and sort order belong to the server account. Density belongs to each device. Opening the same item elsewhere takes over progress updates.

The default listener is loopback only. For a trusted private network, supply `-listen host:port -cert certificate.pem -key private.pem` and connect over HTTPS with a trusted certificate. Keep keys, state and operator files outside the media tree. Do not expose this preview to the public Internet.

For a path such as `/apps/library/`, start the server with `-base-path /apps/library/`. Open [the mounted client](http://127.0.0.1:8174/apps/library/) or pass the same URL with `desktop -server`. A reverse proxy must preserve the prefix and original host. Use TLS to the backend or configure the trusted proxy to set Secure on the session cookie. Use a dedicated origin if neighboring applications are untrusted. A cookie path does not isolate scripts on the same origin.

## Databases and upgrades

- SQLite is the default. For `-db postgres` or `-db mariadb`, configure `LIGHTSTACK_DSN` with a dedicated database using a pgx connection string or MySQL driver DSN respectively.

Schema 18 adds per-account subtitle selections to the family and invitation support in schema 17. Stop the service before upgrading. Keep the matching binaries, Web assets, configuration, media and a consistent database snapshot including SQLite sidecars. To roll back, restore the set together. Changes after the snapshot may be lost.

## Scan and storage folders

Use repeatable `-scan-tree name=directory` grants on a local desktop or server. Also grant a server account permission to manage folders. With the example account configured above, run

```powershell
.\server.exe -media .\Media -state .\service.db -scan-tree Archive=D:\Archive -folder-manager viewer -uploader viewer
```

Open Settings → Scan and storage → Add scan folder. Browse the logical root, enter a mount and choose the current directory. Select up to 32 non-overlapping folders. Optionally enable uploads to a folder for authorized uploaders without a separate `-upload-to` flag. All library accounts can read indexed media. Only grant dedicated media trees, separate from the primary library, state, keys and extensions.

The primary `-media` folder anchors the profile. Change additional selections, stop accepting uploads or remove a folder to hide its media. Files, bookmarks, memberships and progress remain intact. Adding the same folder restores them. Restart checks directory identity and never redirects writes to a missing or substituted folder. Restart after remounting an entire drive. Explicitly remove and add a replacement drive. Avoid swapping disks during scans.

### Managing a shared library

The server can preselect dedicated read-only import trees and writable storage. Create the directories beforehand. Keep the profile, database and upload destination on separate paths. For example, with the account configured above, append these flags to the server command.

```sh
-watch-tree Video=/mnt/library/video -watch-tree Audio=/mnt/library/audio -storage-tree Inbox=/srv/library/inbox -folder-manager viewer -uploader viewer
```

- The first writable tree starts as the preferred upload destination. Initial selections apply only before any folder configuration is saved. Grant additional selectable directories with `-scan-tree`. A manager can change selections and run a scan. Creating a subdirectory also requires upload permission. Read-only trees never accept uploads.
- Physical folders read the current directory directly. Only per-file observations and work identities are indexed. Watched folders use up to two root workers and one heavy inspection slot. Refresh the library to see the latest results.
- The server checks for changes on startup and listens for macOS kqueue, Linux inotify and Windows directory notifications. The fallback check runs every **10 minutes** by default. Set `-scan-interval 20m` or `-scan-interval 1h` at server startup to change it (positive whole seconds, Go duration syntax). Settings reports the active interval. Notifications and checks of pending copies can wake the scanner earlier.
- Notification caps are 48 directories on macOS, 4,096 on Linux and 60 on Windows. The timer also covers directories beyond the limit, unavailable notifications and supported filesystems that do not deliver events.
- Stable files require two matching observations at least three seconds apart and a last modification at least one minute ago. Temporary files and links are skipped. A verified move or matching saved observation can be reused immediately. Unknown copies and replacements must be inspected.
- Schema 16 preserves old video IDs with a one-time compatibility check on pre-upgrade files. That first pass can still read entire videos. Subsequent watched scans with reliable file identities probe new videos without decoding them or hashing the entire stream. Upload receipts and digest-bound comments have separate checks. Unchanged files restore from the SQL index after checking the current filesystem. Back up the database before upgrading.
- Use **Folders** for indexed paths and **Details → Edit details** to correct metadata without rewriting files. Managers and uploaders can edit shared descriptions. In **Collections**, create empty or nested folders, link existing folders, rename and move entries or remove an individual relationship. Only empty folders can be deleted.

For a writable drive populated by other applications, replace the relevant grant with `-watch-storage name=directory`. Repeat it once per independent tree. For example, use `-watch-storage Audio=/mnt/media/audio -watch-storage Video=/mnt/media/video -watch-storage Files=/mnt/media/files -folder-manager viewer -uploader viewer`. Choose exactly one grant per physical directory. Keep `-media` on a separate, small profile directory.

These grants appear as direct upload destinations on a new profile. No separate inbox is required. Existing managed objects under `.lightstack-uploads` remain readable through their original receipts. Back up these hidden directories with the database. Existing files are never moved. The server opens each watch without enumerating its contents at startup. Both kinds of watch rebuild their in-memory indexes in the background. The library may appear empty while files settle. Large files take time to validate. Retain the same watch names and paths to preserve version IDs. Saved folder choices take precedence, so enable uploads in Settings if the folder was previously scan-only.

### Scan logs

The headless server writes JSON lines to stderr. Group events by `scan_id`. Each pass has `scan.start`, per-root `scan.root` outcomes and `scan.finish`. During long reads, `scan.progress` reports at most once per 30 seconds per root as work advances. A blocked disk call can delay it. Only a short opaque root key is logged.

Check `elapsed_ms`, `reused`, `pending`, `errors`, `db_rows` and `db_ms`. `read_bytes` counts logical reads by watched file inspectors. It excludes receipt restoration, operating system cache effects, directory metadata, playback and other processes. `video_probe_bytes` covers format inspection. `legacy_videos` counts compatibility candidates and `video_hash_bytes` measures full video digest reads. `video_hash_ms` accumulates completed hashes. A settled unchanged root should report zero read and write counts.

## Upload destinations

In a local desktop library with persistent state, choose **Upload**. To enable the same action on the server, create a Books subdirectory and replace the server invocation in the example above with the following command.

```powershell
.\server.exe -media .\Media -state .\service.db -upload-to Library=. -upload-to Books=Books -uploader viewer
```

- Uploads are off on the server until both a destination and an authorized account are configured. Repeat either flag for additional choices. Each destination is a label and an existing directory relative to the media root. Use forward slashes and avoid hidden directories and links. Local desktop defaults to the root and accepts the same destination flag.

- For legacy fixed `-upload-to` targets the host copies media to random names in `.lightstack-uploads` under the selected directory. It never moves the original. Back up these directories with the matching database and keep the same absolute media root. After interruption, check the library before selecting files again. Uncommitted files may remain hidden on disk after a crash. A missing or replaced file is unavailable until restored and rechecked at startup. Windows flushes file contents without a separate directory sync.

## Fixed library and extensions

- For the fixed `-media` root only, restart to pick up external changes. Use watched roots for incremental checks.
- Audio import accepts recognized WAV, MP3, FLAC, M4A, AAC, OGG, OGA and Opus files. Playback depends on device decoders. Use a WAV file for the basic playback check.
- The [collection extension](../../internal/extensions/README.md) demonstrates host controls, constrained logic, operator updates and rollback. See [Add-ons](addons.md) for device themes, restricted source adapters and Lua pool configuration.
