## Decisions

Use a catalog separate from the theme repository, with stable IDs, release metadata, preview and package hashes. Resolve bounded sibling filenames or immutable files at pinned GitHub commits. The host can mirror independent package files beside the index without putting them in its source repository. Disable redirects and never send account data. Treat previews and JSON packages as untrusted data.

Native clients verify and persist a snapshot locally. Web users store packages and selection on the server under their own library principal with optimistic concurrency. Read two bounded ZIP members in memory, never extract to disk. Check identity and hashes and keep one previous version for explicit rollback. Restoring defaults keeps the selection of light or dark mode.

## Constraints

The official catalog trusts the project repository over HTTPS and pins each reviewed asset by commit and digest. A compromised index could replace the digests. Independent metadata signatures remain future work. Local archives are user-selected data only and are never considered signed. Source plugins stay outside the installer.

## Extension surface

The [Playnite theme guide](https://api.playnite.link/docs/tutorials/themes/introduction.html), [reference theme](https://github.com/aki-colt/playnite-gensokyo-sunflower-field) and [addon database](https://github.com/JosefNemec/PlayniteAddonDatabase) inform the boundaries below. The reference separates resources, overrides for top and side panels, and installer metadata. MyGo beta.15 supports theme palettes, bitmap and SVG image elements, style functions and reactive layout. Both builds use the same Go presentation code.

| Playnite concept | Shared MyGo implementation | Remaining work |
|---|---|---|
| Constants, brushes | Light/dark palette, named swatches, hex paints and four control states. Validate explicit and inherited text pairs | Check contrast on final composite artwork |
| Media and icons | Inline bounded PNG for brand, folders, library and collections. JPEG library.header with alpha edges and a non-interactive library.canvas | More command slots and optional sanitized vector subset. Only trusted built-in SVG today |
| Control styles | Typed metrics, installed fonts and named single inheritance across class, role, page and component | Font asset lifetime management and per-menu presets |
| Views and templates | Inline and stacked tabs, leading or trailing covers. Fixed command bindings and keyboard access | More named layouts per component. No general XAML, scripts or arbitrary binding |
| Desktop / fullscreen | Shared native and WASM resolver. Cinema removes header and artwork | Optional compact presets |
| Installer metadata | Opt-in catalog, stable ID, device-local snapshot, one latest rollback | Signed public feed, publisher trust and broader version negotiation |

Only the desktop skin package knows about MyGo images. Portable validation runs before persistence. A signal updates the header and navigation independently of page and playback state. Unknown keys fail validation. Omitted icons keep the built-in logo or text-only tab. Restoring defaults reveals the previous operator palette if the user had enabled it.

## Scoped resources

Playnite's DefaultControls/Button.xaml reads brushes and uses a ContentPresenter. DerivedStyles/PlayButton.xaml inherits a named base. Views/LibraryDetailsView.xaml supplies named parts to Controls/Views/BaseGamesView.cs. See the [official guide](https://api.playnite.link/docs/tutorials/themes/introduction.html) and [source](https://github.com/JosefNemec/Playnite/tree/4bd8314f74b8cf9a4fb2001263e7629b93cd6169/source/Playnite.DesktopApp).

Use an optional versioned sheet. Pure Go validates bounded keys, local resources and acyclic named styles before persistence. Templates select an arrangement of fixed host parts. Every editor, action, accessible name, event and decoder stays owned by the host. A per-window resolver caches only used page/role/ID combinations for the active package. MyGo draws textures under content and clips to the control. No dynamic code or filesystem references. Legacy packages need no conversion.

Buttons arrange the icon and label in either order on either axis. Search fields reserve the selected edge for the icon. Toolkit editors and sliders retain their drawing callbacks and use clipped low-opacity overlays. Only host parts exposed by the renderer accept artwork. OS dialogs and native widget internals remain platform-owned. View layouts are presets, with no arbitrary control tree or rebinding of named parts.

## Local verification

Serve a test catalog on loopback. Pass `-addons http://127.0.0.1:8765/index.json` on the standalone desktop or server. Open Settings → Themes, inspect the preview and install. Reopen through the mark during paused playback. Test a malformed update, a valid update, rollback, restore and removal. Verify that media, seek position and appearance mode persist. Check narrow widths and tab navigation.
