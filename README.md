<img src="web/lightstack.svg" width="68" height="68" alt="">

# LightStack

[简体中文](README.zh-CN.md) · Developer preview

Keep a personal media library offline or host it at home. Resume a film or a book from a browser or a native client. Both use the same MyGo interface in English and Simplified Chinese.

- Organize files on disk and find works by title, creator or tag. Save one work in multiple collections without copying it.
- Play music and videos, browse images and read TXT, text EPUB and CBZ. Progress stays with each account.
- Family members can organize each other’s collections and view bookmarks. Only authors can edit their bookmarks.

**Choose a package**　Client includes desktop and CLI for offline or connected use. Server includes the headless host and browser UI. Choose Both for all three programs. Installation starts no services.

[Installation and PATH](docs/operations/install.md) · [CLI reference and coverage](docs/user/cli.md)

Select adjacent ASS or WebVTT tracks from video details or the player. [Subtitle support and limits](docs/user/guide.md).

## Build from source

Use Go 1.27.5 at the repository root. Each build needs a fresh output directory.

```sh
go run ./cmd/bundle -component both
```

Open `out/lightstack-<os>-<arch>` and keep `web/` beside `server`. Build targets are macOS, Linux and Windows on amd64 and arm64. Playback depends on device and browser codecs. Canvas screen reader support is partial.

## Local desktop

Run in Bash from the package directory. Start with a fresh folder and add a UTF-8 text book to try the reader.

```bash
mkdir -p Media
./desktop -media ./Media -state ./local.db
```

In Windows PowerShell use `mkdir Media` and `.\desktop.exe -media .\Media -state .\local.db`.

Close the desktop before using the same profile from the terminal. PATH registration is optional. Windows Setup selects it initially and updates user PATH without a PowerShell script. Portable and macOS clients include a registration script. Open a fresh terminal to check `lightstack --help`.

```sh
./lightstack --version
./lightstack --json --media ./Media --state ./local.db library list
```

## Headless server and browser

For the first run, create an account in Bash from the package directory. Keep private files and state outside the repository and media folder.

```bash
state="$HOME/.lightstack-preview"
mkdir -p Media
if mkdir -m 700 "$state"; then
  (
    read -rs -p 'Password: ' password || exit 1
    printf '\n'
    printf '%s' "$password" | ./server create-account viewer "$state/viewer.json"
  )
fi
LIGHTSTACK_ACCOUNTS="$(cat "$state/viewer.json")" ./server -media ./Media -state "$state/server.db"
```

Open the [Web client](http://127.0.0.1:8174/) and sign in as `viewer` with that password, or connect via `./desktop -server http://127.0.0.1:8174`. Reuse the account file on restart. The server binds to loopback with uploads and external catalogs off by default. All accounts can read indexed media. Keep this preview off the public internet.

## Documentation and contributions

[User guide](docs/user/guide.md) · [Windows, storage, scans and upgrades](docs/operations/server.md) · [Development and tests](docs/development/README.md) · [Architecture](docs/architecture/README.md)

Start contributions with an acceptance case, then run `go test ./...` and `go vet ./...`. Use shareable test fixtures only.

[MIT](LICENSE) · [NOTICE](NOTICE.md) · [Third-party licenses](third_party/notices/THIRD-PARTY.txt)
