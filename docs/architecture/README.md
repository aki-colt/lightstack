# Runtime and data ownership

[Development](../development/README.md) · [Product acceptance](../PRD.md) · [Operations](../operations/server.md)

| Mode | Entry point | Who owns the library? |
| --- | --- | --- |
| Offline desktop | `cmd/desktop` → local adapter | The desktop process owns the files and SQLite state. |
| Connected desktop | `cmd/desktop` → `internal/client` | The selected server owns media, permissions and progress. |
| Browser | `web/index.html` → the same desktop sources built for js/wasm | The current origin and mount select the server. |
| Headless host | `cmd/server` → `internal/transport` | The service owns the library and serves static browser assets. It imports no GUI runtime. |

The UI sends commands and renders replies defined in `internal/wire`. The local adapter and the HTTP handler dispatch to `internal/app`. Enforce authorization and conflicts there and in the relevant storage operation. Keep filesystem access and persistence out of browser code.

Folders come from the filesystem. The index tracks recognized media. Collections link to works independently of paths. Families grant collaborative access to collections and read access to bookmarks. File permissions remain account-specific and progress stays private.

[Extension packages](../../internal/extensions/README.md) contribute host-rendered controls and optional restricted logic. The built-in Lua adapters in `internal/sources` handle external catalogs separately. Neither mechanism gives a browser direct filesystem access.

## Design records

Read [runtime modes](../../openspec/changes/native-desktop-server/design.md), [remote sessions](../../openspec/changes/native-desktop-server/remote-client.md), [storage](../../openspec/changes/native-desktop-server/storage.md), [extension boundaries](../../openspec/changes/native-desktop-server/extensions.md) and [incremental indexing](../../openspec/changes/incremental-media-index/design.md) for the rationale. Proposals can describe future behavior. Check the corresponding tasks and acceptance evidence before treating a goal as shipped.
