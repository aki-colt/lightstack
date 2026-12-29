# Command reference

Run `lightstack --help` for exact signatures. Use `./lightstack` in an unpacked directory or `.\lightstack.exe` in Windows PowerShell. Supply global options before the command. Only the Client and combined selections include this executable.

## Local profile

Close the desktop first. Supply the same media root, SQLite file and any startup grants on each invocation. State belongs to the local profile. Never open an active service database, use a database alias or hard link, or share a state directory across hosts. A persistent sibling `.owner` file holds an OS lock while a current application uses the profile. Leave this file alone. Stop older versions before upgrading.

```sh
./lightstack --media ./Media --state ./local.db library list
./lightstack --json --media ./Media --state ./local.db library search Cloud
./lightstack --media ./Media --state ./local.db collections create Reading
```

Each command opens the library again. Use a long-running server for repeated automation against a large library. A desktop used by itself needs neither credentials nor a server.

## Remote session

```bash
export LIGHTSTACK_SERVER=http://127.0.0.1:8174
export LIGHTSTACK_ACCOUNT=viewer
./lightstack --json health
# Compare data.instance with the intended host before pinning it.
read -r -p 'Expected instance ID: ' LIGHTSTACK_INSTANCE
export LIGHTSTACK_INSTANCE
read -rs -p 'Password: ' pass
printf '%s' "$pass" | ./lightstack --json --password-stdin library list
unset pass
```

Use trusted HTTPS outside loopback. Include any mount prefix. Options `--server`, `--account` and `--instance` replace their environment values. Unset the variables before switching to offline mode. Each authenticated command reads one password from a pipe, uses a fresh session and attempts logout. Automation should pipe from its secret store. No password argument, cookie export, desktop vault access or persistent CLI login is provided. Keep returned media, device IDs, notes, family information and search terms private.

## Coverage

| Product action | CLI family | Boundary |
| --- | --- | --- |
| Version, connection, login | `--version`, `health`, `auth check` | Health probes identity and protocol. Server software version is unavailable through this API. |
| Remembered devices | `devices list/revoke` | Remote only. Persistent sign-in and device naming remain interactive client features. |
| Browse, find, read | `library list/search/info/page` | Search uses the UI's text projection on the loaded snapshot. Check `partial`. No interactive sort, saved filters or streaming player. |
| Work details | `metadata set ITEM REV JSON` | Replace title, aliases, author, year, tags and summary together. Use MetadataRevision from info. No cover editor, transcoder or physical deletion endpoint. |
| Physical folders | `disk roots/list/mkdir/move` | Uses authorized logical paths, file stamp and grants. Rename is a move. No copy or trash API. |
| Scan and storage | `scan list/run/mkdir/set` | Use list to get Revision. Set accepts a complete JSON array of roots. An empty array detaches roots. Startup grants, watcher interval and database engine remain host configuration. |
| Collections | `collections list/create/add/rename/link/unlink/move/remove/move-item/delete` | IDs disambiguate names. Use the latest collections.Revision. Remove acts on one edge. Deleting an empty collection preserves files. `--shelf ACCOUNT` selects a family member. |
| Family | `family show/create/invite/accept/decline/cancel/remove/leave/disband` | Remote only. Accepting shares collections and bookmark visibility. The server checks membership. |
| Video subtitles | `subtitles list ITEM`, `subtitles select ITEM TRACK` | Use an opaque track ID from the list, `auto` or `off`. Applies to this account and video in either mode. No filesystem paths, raw tracks or progress claims. |
| Resume and bookmarks | `progress get/set`, `bookmarks list/add/edit/delete/resolve` | Set deliberately takes over progress. Pages start at zero. Audio/video use milliseconds. Only authors can edit their bookmarks. |
| Import | `upload targets/add` | One ordinary media file per call. Folder pickers, drag/drop and composing multiple pictures into a comic remain GUI features. |
| External catalogs | `sources list/set/search/save` | Requires an operator grant and account selection. Search sends text to selected providers. Save uses a recent server hit and URL. Offline one-shot calls cannot retain the cache for saving links. |
| Artwork queue | `downloads list/add/retry/cancel/clear` | Remote only. Add and retry wait for the session-owned job. New imports require an eligible cached result. No background CLI queue or artwork preview UI. |
| Extensions and preferences | `settings show/set`, `server -check-extensions DIR` | Collection settings and order sync by account. Package staging and rollback are administrator filesystem operations. Local appearance, language and layout are client preferences. |
| Administration | `server create-account`, `server inventory`, `server migrate` | Offline operator tools. No remote user provisioning or operator shell. |

`--yes` is mandatory for commands marked with an asterisk in help. Inspect the list or detail first. The CLI has no general dry run. Re-read state after a timeout before repeating a write.

## Output contract

`--json` emits one JSON value with `schema: 1`, `ok`, numeric `code` and optional `data` or `error`. Default results are indented. Nested API projections retain the field names in `internal/wire`. Parse the code, not the localized error. Empty results may be null.

| Exit | Meaning |
| --- | --- |
| 0 | Success |
| 1 | Rejected, unavailable or unconfirmed operation, including permission failures |
| 2 | Usage, input or confirmation error |
| 3 | Login required or rejected |
| 4 | Reported conflict or stale session |
| 5 | Instance probe or local profile unavailable |

The shared HTTP client intentionally collapses some transport and server errors. A provider may report a failed search in its own Status on an otherwise successful request.
