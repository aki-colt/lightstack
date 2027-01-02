# Change notes

## 0.0.4

- Watch video edge to edge in full screen. Controls float over the picture, hide after 2.5 seconds of idle playback and return on mouse movement or a tap.
- Hold a playing video on a touchscreen for temporary 2× speed. Release to return to the selected speed.
- Select local media or a batch folder before choosing its destination. Follow upload progress in bytes, cancel a transfer and choose collections from a nested list.
- On Windows Web, skip a known crash-prone AAC 7.1 configuration and explain when playback is video-only. The original file stays intact.

## 0.0.3

- Find language, appearance, density and collection order in labeled dropdowns. Settings now groups related choices, uses switches for on/off options and adapts to narrow windows.
- Browse community themes or install a ZIP from a more compact dialog that explains where the theme is saved.
- Keep cover images with their works in the library and CLI search. You can still find the image in its original folder, or edit or collect it as a separate work.

## 0.0.2

- Browse LightStack Addons in Settings → Themes. Preview, install, activate and switch themes without restarting. Import the theme ZIP directly for offline use.
- Desktop stores themes locally. Web installations and active themes follow your server account. Back up the database before upgrading from schema 18 to 19. The new table stores web themes separately from media, family membership and progress.
- The official catalog is contacted on request. Use `-addons=` to disable online browsing or specify a trusted mirror. [Theme guide](docs/operations/addons.md).
- Add bounded Lua execution and operator-managed source adapter updates. Theme installation does not enable media sources.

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

See [installation and rollback](docs/operations/install.md) for platform requirements and upgrade instructions.
