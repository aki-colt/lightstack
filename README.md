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

## On your computer

**Client** includes a native desktop app for Windows, macOS, and Linux. [Open a local folder](docs/operations/server.md#run-locally) and use it offline without an account or a running server.

- Browse by cover, search by title or creator, and combine tags to find works across folders.
- Watch a film with ASS or WebVTT subtitles, play music, or read a CBZ comic, TXT file, or text-based EPUB.
- Save a named bookmark for a scene or page you want to revisit. Your place is saved separately as you go.

## At home

Run **Server** on a NAS or home computer. It watches the folders you choose and adds new media as it arrives. Connect from the desktop app or open the library in a browser.

Start a film on your laptop and pick it up in a browser with the same account. Invite family members to organize collections together and see each other’s bookmarks. Everyone keeps their own playback and reading progress.

[Set up the server and connect your devices](docs/operations/server.md)

## Scripts and AI agents

The `lightstack` CLI ships with **Client**. It provides JSON output and stable exit codes so scripts and AI agents can search a local or hosted library, edit metadata, and organize collections.

To search for “Ocean”, close the desktop app and run this from the unpacked Client directory. Use the same media folder and database as your local library.

```sh
./lightstack --json --media ./Media --state ./local.db library search Ocean
```

[CLI commands and authentication](docs/user/cli.md) · [Development and contributions](docs/development/README.md) · [Architecture](docs/architecture/README.md)

[MIT license](LICENSE) · [Notices](NOTICE.md) · [Third-party licenses](third_party/notices/THIRD-PARTY.txt)
