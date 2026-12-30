# Installation and rollback

[Download the latest release](https://github.com/aki-colt/lightstack/releases/latest) for Windows, macOS (`darwin`) or Linux. Choose `amd64` for 64-bit Intel or AMD processors and `arm64` for Apple silicon or other 64-bit ARM processors.

LightStack is in developer preview. Packages are unsigned and macOS builds are not notarized. Playback depends on your device and browser codecs. See the [user guide](../user/guide.md) for playback and accessibility details.

| Selection | Programs | First run |
| --- | --- | --- |
| Client | desktop, lightstack | Open local media without any server, or connect to an existing instance. |
| Server | server, web/ | Run in a terminal under a dedicated account. No GUI, business CLI or auto-start. |
| Both | Both selections | Choose the local profile or the hosted library explicitly. Use different state files. |

Verify the files against the matching SHA-256 manifest. Use a new, trusted folder per build. Keep the documents and licenses. Use a separate private data directory outside the program and media folders. No installer provisions accounts, changes network interfaces or registers background services.

For first launch, follow the [desktop and server guide](server.md) or [中文启动指南](server.zh-CN.md). Keep the server on a trusted network. It listens on loopback by default.

## Platforms

- **Portable:** extract the selected ZIP (Windows) or tar.gz (Linux and macOS) into a private directory. No PATH changes occur when unpacking. On Unix, `sh cli-path.sh` registers a link in `~/.local/bin`. Use `--no-path` to skip or `--remove` before moving the installation. The script never edits shell profiles. If the directory is outside PATH, use a full path or configure it yourself. Open a new terminal to recheck `lightstack --help`.
- **Windows:** the per-user Inno Setup project offers Client, Server or both. The Client PATH task is initially selected. Setup updates user PATH directly, even with restricted PowerShell execution. Reinstall with the task unchecked to remove the managed entry. Use `/VERYSILENT /TYPE=client /TASKS="!clipath"` to opt out or `/TYPE=server` for a clean Server-only installation. The default base is `%LOCALAPPDATA%\Programs\LightStack`. Portable Client users can run `.\cli-path.ps1 -Mode Enable` or `-Mode Remove` in PowerShell where script policy permits. The portable helper updates user PATH only. On a registration conflict or script failure, invoke the executable directly. Restart the terminal or sign in again if necessary.
- **macOS:** choose components under Customize in the user-domain pkg. Executables live under `~/Applications/LightStack/client` and `~/Applications/LightStack/server`. CLI registration is a separate user step with `sh cli-path.sh` in client. There is no system PATH edit or automatic daemon. The command-line desktop binary has no signed app wrapper. Use a source build if the operating system rejects an unsigned installer.
- **Linux:** the two Debian packages install into `/usr/lib/lightstack/{client,server}` with package-owned links in `/usr/bin`. Choose both packages for a complete install. The names are `lightstack`, `lightstack-desktop` and `lightstack-server`. This requires administrator installation and leaves PATH unchanged. Use portable archives for user-only installs. The desktop needs a supported graphical session and system decoders. Install the local DEB with `apt install ./<client-file>.deb` under administrator authorization so its dependencies resolve. A bare `dpkg -i` cannot fetch missing packages. The native Client requires GTK 4.14 or later (`libgtk-4-1`), `gstreamer1.0-plugins-base`, `gstreamer1.0-plugins-good` and `gstreamer1.0-libav` (Ubuntu universe). Portable builds require the same host libraries. The desktop uses native GTK windows without WebKitGTK. Server requires neither GTK nor GStreamer. The package owns `/usr/bin/lightstack` unconditionally. For a CLI without registration choose portable Client and skip the PATH helper. RPM packaging is pending.

## Verification and rollback

1. Client only, network disconnected. Start with a new test folder and local SQLite profile. Open a book and a supported movie, edit details, save a collection and progress, close and reopen. Check no service survives exit. A temporary loopback decoder endpoint is expected during playback.
2. Client only, remote. Connect to a mounted HTTPS instance, verify its identity and sign in. Confirm the remote scope, then return to the separate local profile.
3. Server only. On a host without a display, follow the [server guide](server.md). Confirm loopback, login, static assets and media access. Ensure that there is no desktop or lightstack executable.

Before upgrading, stop the old programs. Keep a matching snapshot of accounts, configuration, service database, SQLite sidecars and media. Never overwrite a running bundle. Remove only the old managed CLI registration before switching to a new directory. Reinstall the previous binary and matching snapshot together to roll back. Uninstall via the package manager where available. For portable or macOS installs, unregister the command first and remove only the program folder. Keep profile and media directories intact. For existing service installations retain the same startup grants, account files, mount prefix and database paths.
