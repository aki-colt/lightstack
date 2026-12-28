## Boundaries

Install lightstack alongside desktop only. Server-only includes server, web and distribution notices. Package desktop independently with its current offline SQLite mode and remote UI. Keep server and web/ together as an optional component. Existing server administration stays in server. Merging the GUI with the host would add MyGo imports and a Linux dynamic runtime. A single binary containing the listener would defeat omission of the service component. Local CLI support trades a larger executable for direct use of the Go application without a daemon. Never issue SQL from command handlers.

Use explicit media and state paths together for offline commands. Hold a nonblocking OS lock for each persistent SQLite application lifetime across all new native entries. No stale PID checks or automatic takeover. Close older releases first. Do not target a service database for offline access. Remote commands inspect the server identity, optionally pin it, read one password from a pipe, use a temporary session and never enable the device vault. Return selected data, never sessions. Preserve revisions and require confirmation for consequential changes. No arbitrary wire operation passthrough.

## Distribution

Target amd64 and arm64. Start with portable user-directory archives and an optional, unsigned macOS component installer. For Debian consider separate client (including CLI) and server packages, and a full metapackage. For Windows evaluate user-level component choices and silent install alongside portable ZIP. Preserve existing standalone paths and data with side-by-side upgrades. Never register startup, modify authentication or expose a port during installation. Test unsigned builds locally before deciding signing and publishing channels.
