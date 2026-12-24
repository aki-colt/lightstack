# Collection extension host

This increment implements one constrained profile for the bundled collection page and its single-work membership menu. The host projects labels and an activation revision. Library and session authorization, selection and confirmation remain host-owned. A package cannot add deletion, arbitrary commands, credentials, scripts or paths.

## Hot updates

1. Start the server with `-extensions <operator-directory>` in addition to its regular flags. Create a dedicated local directory first, writable only by the operator. Keep it separate from media, uploads, web assets and database files. Do not mount an untrusted share.
2. Copy [manifest.json](manifest.json) to a staging file in this directory. Preserve the supported schema, permissions, scopes, component slots and linked references. Set a higher numeric version such as `1.1.0` and change a page title or context menu label. Each label must be printable and at most 128 UTF-8 bytes.
3. Publish by atomically renaming the staging file to `manifest.json`. The server polls at one-second intervals. A validated upgrade rotates the revision and invalidates outstanding confirmations. Reload the library on a client that has enabled the extension to see the new version. Identical releases are idempotent. A rejected update leaves the current live release intact.
4. To retain that release on restart, keep its reviewed package in the directory. A missing or invalid package at startup leaves the embedded version active. There is no package downloader or signature verifier in this profile. Local installation is an operator trust decision.

## Emergency rollback

Create a file named `rollback` in the same watched directory. Its presence pins the embedded version. The host checks it before reading staged content, including after restart. The marker is never opened, and the server never writes to the watched directory or media library.

In PowerShell, with the current directory set to the operator directory:

```powershell
New-Item -ItemType File -Path ./rollback
```

Check the client after the next poll and refresh. Leave the marker in place while replacing or removing the rejected package. Only after reviewing the staged files, rename the marker to resume upgrades:

```powershell
Rename-Item -LiteralPath ./rollback -NewName rollback.inactive
```

If `rollback.inactive` already exists, choose another unused name. A staged newer version can load immediately after unpinning. The Go method `Host.Rollback` separately provides a one-step, process-local rollback and is not a persistent operator control.

## Optional logic

The experimental scoring ABI is restricted to a single pure `score(i32) -> i32` export, without locals, imports, memory, globals, tables or a start section. Both package files are limited to 16 KiB each. Stage `logic.wasm` before publishing a manifest with `logicAbi` set to 1 and `logicSHA256` set to the lowercase SHA-256 digest of the module. Remove the module for a declaration-only update. The digest pairs the files and does not authenticate their publisher.

The host probes the module with zero in an isolated child before activation. The interpreter has a 150 ms deadline and the parent enforces a two-second process timeout and two concurrent workers. The Go memory limit is a soft target. No OS-level hard resource sandbox is claimed. A successful probe does not imply arbitrary input will succeed. `Host.Score` is a backend operation and does not authorize library writes.

## Verification

Run `go test ./internal/extensions/...` and `go vet ./internal/extensions/...` from the repository root. Tests construct their own small modules in memory. Cases cover malformed or incompatible manifests, undeclared authority, stale confirmations, concurrent updates, failed probes, disabled extensions, persistent rollback and device scope separation.

## Discovery page

The independent [discovery contribution](discovery.json) requires the operator's catalog flags. Its navigation label can be upgraded without replacing collection tools. Stage a copy with a higher version and a new title, then rename it to `discovery.json` in the same watched directory. Refresh the library after polling. An unsupported widget, permission, action, logic module or conflicting navigation label rejects the update. The shared rollback marker pins both profiles to their embedded versions. Removing a staged file alone leaves a live release in memory until restart.

A page label cannot enable a provider or override account settings. The host owns the search form, metadata rendering, external-link validation and immutable catalog selection. The built-in Lua adapters run in the library process with only the host's data access and result functions. Do not load arbitrary Lua code into this interpreter.

## Library palette

Copy the [example theme](theme.json) into the operator directory as `theme.json`. It can be the only package in the directory. After the next poll, refresh the library. Each client chooses **设置 → 使用资料库配色** independently. It can restore the built-in colors at any time.

The `org.lightstack.palette` slot accepts opaque `#RRGGBB` background, surface and accent colors for light and dark themes. Keep the ID, required capability, empty permissions and host API unchanged. Both sides check a contrast ratio of at least 4.5 for notes, links and primary labels. The host owns the typography, controls, foreground colors, focus behavior and layout. Unknown fields and unreadable palettes are rejected.

Publish changes atomically with a higher three-part version. A failed update preserves the active palette in memory. Restart reads only the installed file. A missing or invalid file at startup leaves built-in colors active. The shared rollback marker also disables the optional palette. Refresh after changes to receive the new projection.
