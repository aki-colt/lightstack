<p align="center">
  <img src="./web/lightstack.svg" width="88" height="88" alt="LightStack" />
</p>

<h1 align="center">LightStack</h1>

<p align="center">
  <strong>A personal media library for your computer or home server</strong><br />
  English · <a href="./README.zh-CN.md">简体中文</a>
</p>

<p align="center">
  <strong><a href="https://github.com/aki-colt/lightstack/releases/latest">Download LightStack</a></strong> ·
  <a href="./docs/operations/install.md">Installation</a> ·
  <a href="./docs/user/guide.md">User guide</a>
</p>

LightStack brings your videos, music, photos, comics, and books into one library. Keep your folders the way you like them. A film can belong to both **Weekend picks** and **Documentaries** with just one copy on disk.

## Features

- **Search across folders.** Browse covers, search by title or creator, or combine tags. Edit the details once and every collection shows the update.
- **Organize a series in more than one place.** A collection can sit under both a genre and a creator. Each parent counts a work once, even if it appears in several subcollections.
- **Pick up where you left off.** Sign in to the same server account to resume a film or book on another device. Give a favorite scene or page a named bookmark and a note so you can find it again later.
- **Make the library yours.** Customize the background, surface, and accent colors for light and dark modes with the [sample theme plugin](internal/extensions/theme.json). After you install it, choose **Settings → Use library colors** on each device that should use the palette.
- **Discovery** supports multi-catalog search, a feature still in development.

## On your computer

**Client** includes a native desktop app for Windows, macOS, and Linux. [Open a local folder](docs/operations/server.md#run-locally) and use it offline without an account or a running server.

Play music, switch between ASS and WebVTT subtitles while watching a film, or open a CBZ comic, TXT file, or text-based EPUB.

## At home

Run **Server** on a NAS or home computer. It watches the folders you choose and adds new media as it arrives. Connect from the desktop app or open the library in a browser.

The desktop app and browser share the same interface. Family members can organize collections together and open each other’s bookmarks while keeping their own playback and reading progress.

[Set up the server and connect your devices](docs/operations/server.md)

## Scripts and AI agents

The `lightstack` CLI ships with **Client**. Scripts and AI agents can search a local or hosted library, edit metadata, and organize collections. JSON output and stable exit codes make it easy to pass search results to the next step, such as collecting all films by one director.

To search for “Ocean”, close the desktop app and run this from the unpacked Client directory. Use the same media folder and database as your local library.

```sh
./lightstack --json --media ./Media --state ./local.db library search Ocean
```

[CLI commands and authentication](docs/user/cli.md)

## Tech stack

- **Go and MyGo** power a single UI that builds as a native desktop app and as WebAssembly for the browser. The headless Go server hosts the web app and HTTP API.
- **SQLite** is the default for local and hosted libraries. Servers can also use **PostgreSQL** or **MariaDB**.
- **[Extensions](internal/extensions/README.md)** use manifests to define palettes, collection views, and menu actions. LightStack runs built-in source adapters in Lua and uses wazero for experimental, restricted WebAssembly logic.

[Development and contributions](docs/development/README.md) · [Architecture](docs/architecture/README.md)

[MIT license](LICENSE) · [Notices](NOTICE.md) · [Third-party licenses](third_party/notices/THIRD-PARTY.txt)
