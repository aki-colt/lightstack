<img src="web/lightstack.svg" width="84" height="84" alt="">

# LightStack

[简体中文](README.zh-CN.md)

LightStack is a personal media library. Play a video, read a book and keep your place across devices. A single MyGo interface runs in native windows and in the browser. The Go server works without a desktop environment.

**Developer preview.** This build supports uploads, JPEG, PNG, still GIF, still WebP, MP4, WebM, MKV, MOV, M4V, UTF-8 TXT, text EPUB, CBZ, named bookmarks, collections and progress. The interface supports English and Simplified Chinese. Use a separate test directory and a fresh database. The previous application remains the reference for features awaiting migration. An offline importer can preview a supported subset of a legacy snapshot. Keep the previous installation intact.

Operators can check a staged extension directory with `server -check-extensions <dir>` before publishing. See the [extension guide](internal/extensions/README.md).

## Family and language

Choose English or Simplified Chinese at sign-in or under **Settings → Language**. The browser saves this choice for the site, the desktop client for the OS profile. Save pending edits before switching. Titles, collection names, bookmark contents and custom extension labels stay in the original language.

1. Sign in with separate accounts on the same server. Under **Settings → Family**, create a family and invite another account by name. The recipient can refresh and accept or decline in Settings. Standalone local libraries have no family menu.
2. Each account can belong to one family. The organizer manages invitations and membership, and members can leave. The 16 places include pending invitations. Joining exposes all existing and future collections, saved links and bookmarks to family members.
3. In **Library** or **Collections**, select a member to view and organize their collections. Select **My collections** to switch back. Adding or removing entries changes the selected member's collections. Media files are unaffected. File, scan and upload permissions still belong to the signed-in user.
4. The reader and player list your bookmarks separately from those of other members. Only the author can edit or delete a bookmark. Opening a family bookmark changes only your own progress.
5. Leaving, removal or disbanding blocks future access. Refresh any open views to discard previously displayed data. Each person keeps their own collections and bookmarks. The server still grants media access separately.

Schema 17 adds household and invitation state. Before updating, stop the service and save a consistent snapshot with its matching binary and Web assets. Restore all three together for rollback.

To add a language, copy `internal/locale/messages/en.json` into that directory under a BCP 47 tag, set `language.name`, translate the values and preserve all formatting arguments. Run `go test ./internal/locale ./cmd/desktop` and rebuild. The client discovers catalogs at build time.

## Build

Use Go 1.27.5. Run from the repository root.

```sh
go mod verify
go test ./...
go vet ./...
go run ./cmd/bundle
```

Open the new directory under `out/lightstack-<os>-<arch>`. Each build requires an unused destination. Optional flags include `-os linux -arch amd64`. Keep the web folder next to the server. Desktop playback requires a supported platform decoder. Browser playback depends on a supported codec. MyGo can fall back to software rendering when WebGL2 is unavailable. Chromium has passed book navigation in this mode. Video was verified with WebGL2. The headless executable needs neither.

## Run locally

From the package directory on Windows, create a media folder, add your own test files, then start the client.

```powershell
New-Item -ItemType Directory -Path .\Media
.\desktop.exe -media .\Media -state .\local.db
```

On Linux and macOS use `./desktop` and `./server` with the same options. The client can work offline. It temporarily exposes only the selected movie to the system decoder on a random loopback port.

Switch libraries in **设置 → 切换资料库**. Enter the complete HTTPS service URL including its mount, choose **检查连接** and verify the instance before connecting. HTTP is allowed only on loopback. **返回本机库** reopens the initial local profile or the default one for a remote-only launch. Switching keeps any remembered device active. Choose **退出** to revoke it. Web clients stay on their original server.

Desktop verifies the deployment ID and API version without sending cookies before each authenticated request. TLS authenticates the host. A database copy retains the same instance ID for the same library and mount. This preview uses schema 17 and scopes native credentials and device preferences by instance. Sign in once again if upgrading from an earlier desktop preview. Back up the database while the server is stopped before upgrading.

## Connect a browser or remote desktop

The **访问密钥** field takes your account password. Any nonempty password fits the policy, including one character. Spaces are significant. Use a long, unique password to reduce guessing risk. The existing 8 KiB login request limit includes the JSON fields. Password length is independent of AES key size.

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

Open [the Web client](http://127.0.0.1:8174/) or run `.\desktop.exe -server http://127.0.0.1:8174`. On desktop, check the displayed service address and instance ID and select **连接此服务器**. Enter `viewer` and the generated key. Ordinary sessions expire after 12 hours or a server restart. Each configured account can read the entire configured directory. Progress, collections and sort order belong to the server account. Density belongs to each device. Opening the same item elsewhere takes over progress updates.

The default listener is loopback only. For a trusted private network, supply `-listen host:port -cert certificate.pem -key private.pem` and connect over HTTPS with a trusted certificate. Keep keys, state and operator files outside the media tree. Do not expose this preview to the public Internet.

For a path such as `/apps/library/`, start the server with `-base-path /apps/library/`. Open [the mounted client](http://127.0.0.1:8174/apps/library/) or pass the same URL with `desktop -server`. A reverse proxy must preserve the prefix and original host. Use TLS to the backend or configure the trusted proxy to set Secure on the session cookie. Use a dedicated origin if neighboring applications are untrusted. A cookie path does not isolate scripts on the same origin.

## Playback controls

Click the picture or press Space or K to play or pause. Click the timeline or drag and release to seek. Left and Right move five seconds, J and L move ten, and 0 through 9 jump to 0% through 90%. Home and End go to the start and end. Returning saves the confirmed position.

Double-click the picture or press F for full screen. Escape exits. Use Up and Down for video volume, M for mute, and the speed menu for 0.5× to 2× playback. Browser and system support varies.

## Covers and collection names

Select any earlier folder in the path above the collection to jump to it. **全部收藏** returns to the root, even when a shared folder has several parents.

The count on each collection includes all nested collections. A work counts once per collection even if several paths lead to it. Inside a collection, **本层作品** lists works saved directly there.

The client keeps the last 128 decoded thumbnails in memory. Paging and saving a favorite reuse them. Use **刷新** to reload changed images. Signing out or changing libraries clears the cache.

Collections may share a name, even under the same parent. Pick an existing collection by its path and, when needed, the short identifier next to its name. Choose **新建收藏夹** to create a separate one. Renaming a collection preserves its links and items.

Upgrade the server and Web assets together. Stop the service and save a consistent snapshot of the database (including any SQLite sidecars) with the old release. Schema 15 retains existing folder keys and adds display labels. To roll back, restore the matching release and snapshot together. Later changes will be lost.

## Filter the library

Search across titles, aliases, authors and tags. Open **筛选和排序** for media types, complete tags and ascending or descending title or year order. Each page renders up to 24 results. Filters use the loaded library and leave collections unchanged. The client warns if some fields are unavailable because metadata is deferred.

## Appearance

Choose system, light or dark under **设置 → 当前设备的外观**. The device saves appearance independently from density by account and instance. Captions and timed comments keep white text on a dark backing.

Place the [example palette](internal/extensions/theme.json) in the server or local desktop `-extensions` directory. Refresh and choose **使用资料库配色** in settings. See the [extension guide](internal/extensions/README.md) for supported fields, hot updates and rollback.

## Discover public domain artwork

In **详情**, choose **收藏原站条目** to keep an online reference in the same collections as local files. The server verifies the selected result against your recent search. An expired selection requires a new search. Opening **收藏夹** reads the saved metadata offline. Only **打开原站详情** visits the source. Store up to 256 distinct links per account. Removing one membership keeps other folders and local files intact.

Choose **本页筛选和排序** to order the current source page by title or year. When the source supplies subject labels, select an exact tag or inspect them in **详情**. Filters reset on a source or page change and issue no network requests. There is no view-count sort for catalogs without this data.

Append `-source artic` to the server or standalone desktop command. Enable the Art Institute of Chicago in **设置 → 搜索来源**. Search for a work or artist such as `Water Lilies Claude Monet` in **发现**. Choose **详情 → 预览图片**. Search and preview leave the library unchanged. With upload rights, choose a destination and an optional collection, then click **下载入库**. All library users can see imported works.

Only results marked public domain by the [museum API](https://api.artic.edu/docs/) with a valid image ID are shown. The operator retrieves an 843-pixel-wide JPEG from the official IIIF service. Search again if the account's five-minute result expires or changes. **下载任务** shows your queue. Use **取消下载** for unfinished jobs, **重试** after cancellation or failure, or **清除记录** to remove a finished record without deleting the file. Check the queue before submitting a second request. Each library runs one job at a time with up to 32 records per account and 256 total. Signing out cancels pending work from that login. Restarting the process discards the queue and keeps committed imports.

## Discover books and papers

External sources are off by default. To offer both catalogs, append `-source openlibrary -source crossref` to the server command above or to a standalone desktop command. A remote desktop uses the server's catalog. No request is made on startup.

1. In **设置 → 搜索来源**, enable one source or use **全部启用**. Accounts have separate selections. **全部停用** cancels the account's pending searches.
2. Open **发现** and enter a title or keywords. Both enabled catalogs are checked by default. Clear a checkbox to exclude a catalog from this query. Switch results without searching again. Paging and manual retries affect only that catalog.
3. Choose **详情** for bibliographic information and **打开原站详情** for a validated external record, when present. The original site may redirect to its publisher. The adapters provide metadata only.

Search sends your keywords to the selected [Open Library search API](https://openlibrary.org/dev/docs/api/search) or [Crossref REST API](https://www.crossref.org/documentation/retrieve-metadata/rest-api/). Each catalog allows one in-flight request and at most one start per second, with an eight-second deadline, ten pages of up to ten results, direct HTTPS and no automated retries. Successful responses are cached in memory per account for up to five minutes. Reviewed Lua adapters are embedded in the library host. They have no file access, network client or UI bridge.

## Remember a device

Select **记住此设备 30 天** on a private device and optionally give it a name. On startup the client tries the current session, then a remembered login. If the session expires while working, select **使用已记住的设备**. A successful renewal rotates the credential and keeps the original 30-day deadline. Sign in again after that deadline.

- **设置 → 管理登录设备** lists this account's remembered devices. Select **撤销** and confirm to stop a device's session and future renewals. Signing out online also revokes this device. If offline, confirm revocation on a connected device. The browser cannot clear HttpOnly cookies while disconnected.
- Windows uses Credential Manager for the most recent remembered login per server address and mount. Browsers rely on HttpOnly cookies. Other native systems and Windows without the vault use memory only. Use one server process per profile, a stable account key and a persistent database. Use TLS through to the backend for remote device operations. Only loopback permits HTTP. Use a dedicated hostname since browser cookies span ports.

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
- Use **原始目录** for indexed paths and **资料 → 编辑资料** to correct metadata without rewriting files. Managers and uploaders can edit shared descriptions. In **收藏夹**, create empty or nested folders, link existing folders, rename and move entries or remove an individual relationship. Only empty folders can be deleted.
- Audio import accepts recognized WAV, MP3, FLAC, M4A, AAC, OGG, OGA and Opus files. Playback depends on device decoders. Use a WAV file for the basic playback check.

### Scan logs

The headless server writes JSON lines to stderr. Group events by `scan_id`. Each pass has `scan.start`, per-root `scan.root` outcomes and `scan.finish`. During long reads, `scan.progress` reports at most once per 30 seconds per root as work advances. A blocked disk call can delay it. Only a short opaque root key is logged.

Check `elapsed_ms`, `reused`, `pending`, `errors`, `db_rows` and `db_ms`. `read_bytes` counts logical reads by watched file inspectors. It excludes receipt restoration, operating system cache effects, directory metadata, playback and other processes. `video_probe_bytes` covers format inspection. `legacy_videos` counts compatibility candidates and `video_hash_bytes` measures full video digest reads. `video_hash_ms` accumulates completed hashes. A settled unchanged root should report zero read and write counts.

For a writable drive populated by other applications, replace the relevant grant with `-watch-storage name=directory`. Repeat it once per independent tree. For example, use `-watch-storage Audio=/mnt/media/audio -watch-storage Video=/mnt/media/video -watch-storage Files=/mnt/media/files -folder-manager viewer -uploader viewer`. Choose exactly one grant per physical directory. Keep `-media` on a separate, small profile directory.

These grants appear as direct upload destinations on a new profile. No separate inbox is required. Existing managed objects under `.lightstack-uploads` remain readable through their original receipts. Back up these hidden directories with the database. Existing files are never moved. The server opens each watch without enumerating its contents at startup. Both kinds of watch rebuild their in-memory indexes in the background. The library may appear empty while files settle. Large files take time to validate. Retain the same watch names and paths to preserve version IDs. Saved folder choices take precedence, so enable uploads in Settings if the folder was previously scan-only.

### Physical folders and works

On macOS and Linux servers, use **上传** to select media first. Browse a granted writable storage tree, create or enter real folders and select the current directory. Each file keeps its original name and extension unless you supply another name. An existing name is a conflict. An explicit comic conversion produces one CBZ. Batch uploads commit per work. If one fails, earlier successes stay on disk. The Web client also accepts dropped files and supports directory selection in compatible browsers, preserving relative paths for up to 512 supported media files. Creating folders requires both manager and uploader grants.

- **原始目录** shows the mounted filesystem under authorized storage roots. Rename and move with **整理**. Destinations must be on the same filesystem and cannot replace existing entries. Hidden, temporary and linked entries are excluded. Folders containing legacy managed objects cannot be moved as a unit.
- **资源库** presents works. Local clues such as a parsed year, comic structure, artist separator or adjacent artwork can qualify a scanned item. Other loose watch files remain accessible in the directory. Edit their metadata to organize them. An indexed image or first comic page can serve as artwork. For sibling art use the same stem, `cover` or `folder`.
- **收藏夹** organizes virtual memberships. A work may appear under several collections without copying its file. Tags are independent of paths. Separate labels with commas and enter multiple tags in the exact filter to require all of them.

Use the app to move indexed media so it can retain work associations. External moves, edits during a move and a crash between filesystem publication and database commit can require reconciliation. Keep backups. Servers without exclusive rename support retain the original managed upload flow.

## One-time transfer utilities

These tools are for private transfers of existing data. New installations can skip this section.

Use the offline commands below on private, isolated copies only. Never run either installation against the other's writable directories. The inventory, snapshot and media must correspond to the same frozen revision. Keep both JSON files outside the media tree. Do not copy provider credentials or sessions.

```sh
./server inventory -media ./frozen -out ./index.json
./server migrate -media ./copy -legacy ./record.json -inventory ./index.json -account viewer -state ./new.db
```

1. Generate the inventory on a read-only Linux snapshot preserving the original inodes and timestamps. For a secondary root, pass the old namespace, e.g. `-prefix @NAS/mount/books`. A regular file copy alone cannot recover lost inode identities. The inventory includes supported indexed files only.
2. Use a separate media copy with identical relative paths for the second command. For offline desktop use `-account 本机`. Each JSON input is limited to 64 MiB. The preview creates no profile. Review `Skipped` and the grouped `Omitted` counters. `Items` counts verified editions and `Folders` counts folder links. Metadata is shared. Marks and links belong to the specified account.
3. Repeat the migration command with `-apply <Fingerprint>` using the exact preview value. Only add `-allow-partial` if you accept every omission. Existing databases and journal files block publication. This importer targets a new SQLite profile only. On Unix the target filesystem must support hard links.
4. Start the new binary with the same `-media ./copy -state ./new.db`. Compare metadata, folders, named bookmarks and resume positions. To roll back, stop the preview and restart the previous installation against its untouched data. Retain the new database and copy for later use. Changes do not sync across profiles.

This stage handles one root per profile. Nested folders become slash-separated paths and direct favorites go to ★. Video seconds become milliseconds. TXT and compatible EPUB anchors select the containing reader page. CBZ marks follow the archive member. Unmatched records, prior history, completion flags, external links, jobs, cover files and multi-file albums have no full equivalent yet. Keep the original snapshot.

## Upload a work

In a local desktop library with persistent state, choose **上传**. To enable the same action on the server, create a Books subdirectory and replace the server invocation in the example above with the following command.

```powershell
.\server.exe -media .\Media -state .\service.db -upload-to Library=. -upload-to Books=Books -uploader viewer
```

- Uploads are off on the server until both a destination and an authorized account are configured. Repeat either flag for additional choices. Each destination is a label and an existing directory relative to the media root. Use forward slashes and avoid hidden directories and links. Local desktop defaults to the root and accepts the same destination flag.
- Choose one work, or select 2–512 JPEG, PNG, still GIF or still WebP files for one CBZ in the order returned by the picker. Select the destination, confirm the title, add comma-separated collection names and expand **填写更多资料** for author, year, alias, tags and description. Choose **上传并入库**. All library users can see the work and metadata. Collections are visible to the account and its family.
- Limits per upload are 4 GiB for a supported self-contained MP4, M4V, MOV, MKV or WebM movie ([container limits](openspec/changes/movie-formats/proposal.md)), 8 MiB for UTF-8 TXT or one still image, 64 MiB for text EPUB and 128 MiB for CBZ or a set of images including archive overhead. Image limits below also apply. The host checks structure and does not transcode. Actual playback depends on the device. Only one import can run at a time, with a 30-minute request limit.
- For legacy fixed `-upload-to` targets the host copies media to random names in `.lightstack-uploads` under the selected directory. It never moves the original. Back up these directories with the matching database and keep the same absolute media root. After interruption, check the library before selecting files again. Uncommitted files may remain hidden on disk after a crash. A missing or replaced file is unavailable until restored and rechecked at startup. Windows flushes file contents without a separate directory sync.

## Reading and bookmarks

Library and collection rows show the last confirmed page or playback time. Use **筛选和排序 → 仅看有进度的作品** to limit the list to works with a saved position beyond the beginning. Returning to page one or time zero clears this indicator. Bookmarks remain available. Refresh to see changes from another device.

In a browser, the accessibility tree exposes the current reading page, plain text and a quiet playback timer. The canvas navigation is not yet fully accessible. If loading fails, use **重新加载** to retry on the same path.

Choose **添加书签** in the reader or player. The editor captures the current page or pauses at the current video time. Choose **书签** to jump, edit the annotation or confirm deletion. Editing preserves the location. Marks are scoped to one account and edition, independently of automatic resume. You can save 200 per work, with 80 characters for a name and 500 for a description. Named video locations require a readable movie duration.

- Text EPUB uses unencrypted linear UTF-8 XHTML in spine order. Maximum archive and declared expanded size are 64 MiB each, with up to 2,048 entries and 8 MiB of text. Complex styling, embedded audio and fixed layouts are unsupported.
- CBZ displays JPEG, PNG, still GIF and still WebP pages in natural file order. Earlier mixed uploads keep their original pagination. Scanned mixed comics with newly recognized pages receive new version IDs. Supported archives are ordinary single-volume ZIP files up to 512 MiB with at most 4,096 entries and a 512 KiB central directory. Each page is limited to 8 MiB and 12 megapixels with neither dimension above 8,192 pixels.
- This build upgrades a portable preview database to schema 17. Take a consistent snapshot first. Creation receipts keep only identifiers after deletion to reject delayed retries.

## Library and storage

- Startup scans the directory recursively and hashes each item. Large libraries can start slowly. Restart after adding or replacing files outside the app. Refresh reloads the current index. Content or relative path changes create a new item version.
- Put plain WebVTT cues in `Film.vtt` next to `Film.mp4`. Optional `Film.mp4.danmaku.json` contains a lowercase `sha256` for the movie and a `comments` array of objects with integer `ms` and plain `text`. Text books are limited to 8 MiB.
- SQLite is the default. For `-db postgres` or `-db mariadb`, configure `LIGHTSTACK_DSN` with a dedicated database using a pgx connection string or MySQL driver DSN respectively. Back up before upgrades. Stop the service and restore the matching database snapshot and executable together for rollback.
- The [collection extension](internal/extensions/README.md) demonstrates host controls, constrained logic, operator updates and rollback. External Lua packages, arbitrary UI plugins and a marketplace are outside this preview.

## Development

The [acceptance criteria](docs/PRD.md) and [architecture](openspec/changes/native-desktop-server/proposal.md) separate current behavior from release goals. To include network databases in the store tests, set `LIGHTSTACK_TEST_POSTGRES` and `LIGHTSTACK_TEST_MARIADB` to isolated disposable databases and run `go test -count=1 -v ./internal/store`. Missing network configurations are skipped.

[MIT](LICENSE) · [NOTICE](NOTICE.md) · [Third-party licenses](third_party/notices/THIRD-PARTY.txt)
