# Lightstack

[简体中文](README.zh-CN.md)

Lightstack is a personal media library. Play a video, read a book and keep your place across devices. A single MyGo interface runs in native windows and in the browser. The Go server works without a desktop environment.

**Developer preview.** This build supports MP4, UTF-8 TXT, text EPUB, CBZ, named bookmarks, collections and progress. The interface is currently in Chinese. Use a separate test directory and a fresh database. The previous application remains the reference for features awaiting migration. This build cannot import its database or replace its installation.

## Build

Use Go 1.27.5. Run from the repository root.

```sh
go mod verify
go test ./...
go vet ./...
go run ./cmd/bundle
```

Open the new directory under `out/lightstack-<os>-<arch>`. Each build requires an unused destination. Optional flags include `-os linux -arch amd64`. Keep the web folder next to the server. Desktop playback requires a supported platform decoder. Browser playback needs WebGL2 and a supported video codec. The headless executable needs neither.

## Run locally

From the package directory on Windows, create a media folder, add your own test files, then start the client.

```powershell
New-Item -ItemType Directory -Path .\Media
.\desktop.exe -media .\Media -state .\local.db
```

On Linux and macOS use `./desktop` and `./server` with the same options. The client can work offline. It temporarily exposes only the selected movie to the system decoder on a random loopback port.

## Connect a browser or remote desktop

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

Open [the Web client](http://127.0.0.1:8174/) or run `.\desktop.exe -server http://127.0.0.1:8174`. Enter `viewer` and the generated key. Sessions expire after 12 hours or a server restart. Each configured account can read the entire configured directory. Progress, collections and sort order belong to the server account. Density belongs to each device. Opening the same item elsewhere takes over progress updates.

The default listener is loopback only. For a trusted private network, supply `-listen host:port -cert certificate.pem -key private.pem` and connect over HTTPS with a trusted certificate. Keep keys, state and operator files outside the media tree. Do not expose this preview to the public Internet.

For a path such as `/apps/library/`, start the server with `-base-path /apps/library/`. Open [the mounted client](http://127.0.0.1:8174/apps/library/) or pass the same URL with `desktop -server`. A reverse proxy must preserve the prefix and original host. Use TLS to the backend or configure the trusted proxy to set Secure on the session cookie. Use a dedicated origin if neighboring applications are untrusted. A cookie path does not isolate scripts on the same origin.

## Reading and bookmarks

Choose **添加书签** in the reader or player. The editor captures the current page or pauses at the current video time. Choose **书签** to jump, edit the annotation or confirm deletion. Editing preserves the location. Marks are scoped to one account and edition, independently of automatic resume. You can save 200 per work, with 80 characters for a name and 500 for a description. Named video locations require a readable MP4 movie duration.

- Text EPUB uses unencrypted linear UTF-8 XHTML in spine order. Maximum archive and declared expanded size are 64 MiB each, with up to 2,048 entries and 8 MiB of text. Complex styling, embedded audio and fixed layouts are unsupported.
- CBZ displays JPEG or PNG pages in natural file order. Supported archives are ordinary single-volume ZIP files up to 512 MiB with at most 4,096 entries and a 512 KiB central directory. Each page is limited to 8 MiB and 12 megapixels with neither dimension above 8,192 pixels.
- This build upgrades a portable preview database to schema 5. Take a consistent snapshot first. Creation receipts keep only identifiers after deletion to reject delayed retries. The old React application's data format still requires a separate import.

## Library and storage

- Startup scans the directory recursively and hashes each item. Large libraries can start slowly. Restart after adding or replacing files. Refresh reloads the current index. Content or relative path changes create a new item version.
- Put plain WebVTT cues in `Film.vtt` next to `Film.mp4`. Optional `Film.mp4.danmaku.json` contains a lowercase `sha256` for the movie and a `comments` array of objects with integer `ms` and plain `text`. Text books are limited to 8 MiB.
- SQLite is the default. For `-db postgres` or `-db mariadb`, configure `LIGHTSTACK_DSN` with a dedicated database using a pgx connection string or MySQL driver DSN respectively. Back up before upgrades. Stop the service and restore the matching database snapshot and executable together for rollback.
- The [collection extension](internal/extensions/README.md) demonstrates host controls, constrained logic, operator updates and rollback. Lua source packages, arbitrary UI plugins and a marketplace are outside this preview.

## Development

The [acceptance criteria](docs/PRD.md) and [architecture](openspec/changes/native-desktop-server/proposal.md) separate current behavior from release goals. To include network databases in the store tests, set `LIGHTSTACK_TEST_POSTGRES` and `LIGHTSTACK_TEST_MARIADB` to isolated disposable databases and run `go test -count=1 -v ./internal/store`. Missing network configurations are skipped.

[MIT](LICENSE) · [NOTICE](NOTICE.md) · [Third-party licenses](third_party/notices/THIRD-PARTY.txt)
