# Change notes

## 0.0.1

First public release. Packages are unsigned and macOS builds are not notarized.

- Organize local media in collections, share with family members and keep per-account playback and reading progress.
- Fix Windows Client PATH registration under restricted PowerShell policies and test the installer before uploading artifacts.
- Declare GTK 4.14+ and GStreamer for the Linux Client and explain identifiable missing decoders in the player.
- Separate Client (desktop and CLI), headless Server, and combined builds. Standalone desktop use still needs no server.
- Add offline and authenticated terminal actions, JSON output and explicit confirmations. See the [command matrix](docs/user/cli.md).
- Add per-account external ASS and WebVTT selection in schema 18. Back up the database before upgrading. Native processes reserve each persistent SQLite profile while open. Close older clients before upgrading.
- Move media filtering and collection navigation into focused Go packages. Capture the active family scope before dispatch.
- Add native release automation, component archives, installer projects and bilingual setup guides.

Review [release checks](docs/development/release.md) before tagging. Signing and full platform verification are pending.
