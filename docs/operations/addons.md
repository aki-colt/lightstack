# LightStack Addons

[中文](addons.zh-CN.md)

## Install a theme

Open **Settings → Themes → Browse themes**. Choose Preview or Install and enable. To install offline, choose **Install from ZIP**, select the theme release asset (not the source archive) and click Enable. Try [Hakugyokurou](https://github.com/aki-colt/lightstack-hakugyokurou-theme/releases/latest). The header mark reopens the manager during playback.

Desktop themes stay in the local profile per library and account, even for remote connections. Browser themes and the active selection are stored on the server under your account. Other browsers get the saved selection on next login or reload. Appearance mode stays device-local. Keep up to five themes and roll back the most recent update. Restore default or uninstall without affecting media or other accounts.

The standalone client or server contacts the [official index](https://github.com/aki-colt/lightstack-addons) on request. Disable browsing with `-addons=` or use `-addons https://example.org/catalog/index.json`. Remote clients use the server catalog. Only literal loopback allows HTTP. URLs must end in `/index.json` and exclude credentials, redirects, queries and fragments.

Schema 1 metadata uses SHA-256 and sibling filenames or commit-pinned GitHub Raw URLs. Supported ranges are exactly `>=1.0.0 <2.0.0` for API and either `>=0.0.2 <1.0.0` or legacy `>=0.0.1 <1.0.0` for the host. A ZIP (≤256 KiB) contains only manifest.json (≤16 KiB, one entry with Package.URL set to theme.json and its SHA-256) and theme.json (≤192 KiB). The online entry pins the whole ZIP. The legacy JSON format still works for catalogs. Icons are PNG (≤128×128, ≤24 KiB each). Use trusted publishers. Checksums detect changed bytes but do not sign a package.

### Theme contributions

The host resolves semantic keys without consulting a theme's ID. Omitted values inherit defaults. The light and dark palette can add Text, Muted, OnAccent and Border. Text pairs require contrast of at least 4.5 on the base colors. The host derives hover and focus states.

| Declaration | Supported slots or choices |
|---|---|
| Icons | `brand`, `nav.folders`, `nav.library`, `nav.collections` |
| Backgrounds | `library.header`, `library.canvas` with a fixed 5% wash. Both stay off media surfaces |
| Type | Body and Display family names, BodySize, HeadingSize, TitleSize, TitleWeight. The serif alias requests a platform serif. Glyph coverage depends on the device |
| Layout | Navigation inline or stacked, Cover leading or trailing. Gap, IconSize, Indicator, FontSize, Radius, HeaderHeight, ContentWidth, CardRadius, CardBorder, CardGap, CoverWidth and Spacing |

Use the theme.header capability for both backgrounds and theme.layout for typography and component metrics. Only installed fonts are selected. No custom font binaries or scripts are loaded. The old operator palette stays independent.

### Control styles

Declare `theme.layout` for the optional `Controls` map and `theme.icons` for PNGs. Both renderers keep the host actions and editor state. For example, the following package fragment gives a search field an inset trailing icon when one is available.

```json
{"Controls":{"search":{"Face":"paper","Focus":"surface","Border":1,"IconSide":"trailing","IconSize":20},"upload":{"Face":"accent","Hover":"shade","Pressed":"tint","Weight":600}}}
```

| Roles | Host template and optional icon keys |
|---|---|
| `button primary tool toolbar upload filter` | Labeled actions and command groups. `action.upload`, `action.filter`, and the optional discovery tab `nav.discovery` |
| `input search select check form` | Single-line, password, multiline and autocomplete editors, plus field groups. Search inherits input styles and reserves space for `action.search` |
| `path crumb current separator row` | Disk, destination and collection paths, tree and list rows. `path.back`, `path.up`, `path.separator`, `file.folder`, `file.document` |
| `menu dialog` | Overflow, speed and subtitle triggers, theme dialog. `action.menu` replaces the overflow dots |
| `player transport slider` | Playback bar, transport actions and slider containers. `player.play`, `player.pause`, `player.mute`, `player.sound`, `player.expand`, `player.shrink` |

- `Face`, `Hover`, `Focus`, `Pressed` and `Disabled` pair text with a background. Choose `plain`, `paper`, `surface`, `muted`, `tint`, `shade`, `accent` or `cinema` (dark surface even in light mode). Use cinema on the player for coordinated captions. States apply where the host supports them.
- Use an installed `Font`, `Size` 13–18, `Weight` 400–700 in steps of 100, `Radius` 1–8, `Border` 1–2, `PaddingX` 1–18, `PaddingY` 1–12, `Gap` 1–14 or `MinHeight` 24–48. Zero inherits. `IconSize` is 14–24 and `IconSide` is `leading` or `trailing` on compound actions and search.
- The host retains hit targets, selection, text truncation, media surfaces and event handling. System file dialogs, OS menus, IME candidates and toolkit-drawn internals such as slider thumbs are outside this template API. Older preview hosts reject unknown fields or icons.

### Scoped styles and templates

The optional `Sheet` v1 needs a sheet-aware preview host and `theme.layout`. Older Controls packages still work. For this fragment include `theme.icons` and supply the PNGs for `nav.collections`, `brand`, `action.search` and `action.upload` in the package's Icons map. Settings inherits a border and a blossom. Refresh keeps its existing tool style.

```json
{
  "Sheet": {
    "Version": 1,
    "Colors": {
      "plum": {"Light": "#793C59", "Dark": "#FAC3DB"},
      "paper": {"Light": "#FFF8FA", "Dark": "#34304B"}
    },
    "Styles": {
      "base": {"Foreground": "@plum", "Background": "@paper", "Metrics": {"Border": 1}},
      "petal": {"BasedOn": "base", "BorderColor": "@plum", "Metrics": {"Radius": 3}}
    },
    "Types": {"editor": {"BorderColor": "@plum"}},
    "Roles": {"path": {"BasedOn": "base"}},
    "Pages": {"library": {"search": {"BasedOn": "base", "Metrics": {"MinHeight": 42}}}},
    "IDs": {
      "nav.settings": {"BasedOn": "petal", "Icon": "nav.collections", "Template": "icon-label"},
      "library.search": {
        "Template": "editor-icon", "States": {"focus": {"BorderColor": "@plum"}},
        "Art": {"Image": "brand", "Opacity": 15, "Align": "right", "MinWidth": 360}
      },
      "upload.choose": {"Template": "icon-above"}
    }
  }
}
```

The resolver starts with host defaults and Controls, then applies type → role → page/role → ID → active state. A rule inherits up to eight named ancestors via `BasedOn`. Set only the fields you need. Unknown selectors, cycles, unresolved resources and incompatible templates fail installation.

- Types group buttons (`button`), text fields (`editor`), containers (`panel`), path text (`label`), toggles and selects (`choice`), and sliders (`range`). Roles and Metrics follow Controls above.
- Pages accept role maps under `library collections folders settings discovery upload movie reader downloads devices connections login scan`. Use stable IDs to target one instance regardless of language or position.

- `nav.refresh nav.settings nav.downloads nav.upload`
- `library.search collections.search discovery.search library.filter`
- `disk.path collections.path upload.path upload.choose upload.submit`
- `themes.dialog player.bar player.seek player.volume`

Use `#RRGGBB` or `@name` for Foreground, Background and BorderColor, including in `States` under hover, focus, pressed or disabled. A named color needs both Light and Dark. Supply readable pairs and check combined states on the actual artwork.

`Icon` and `Art.Image` refer to packaged icons or `Sheet.Images` (up to 12 named base64 PNGs, each ≤256×256 and ≤24 KiB, requires `theme.icons`). Up to 16 distinct fills, 48 colors and 32 named styles fit within the package budget. Set Opacity to 1–35 percent. Fit accepts contain (default), cover or stretch. Align accepts left, center (default) or right. Optional MinWidth (1–1440 logical units) hides decoration on small controls. Editors keep their own text rendering with artwork overlaid at low opacity.

Use `icon-label`, `label-icon`, `icon-above` or `icon-below` on compound buttons and `editor-icon` or `icon-editor` on searches. These presets arrange existing parts. No new handlers, arbitrary view trees, bindings or scripts are accepted.

## Source adapters

Add `-source openlibrary -source-addons /private/adapters` to the launch command. Use a private local directory outside all media and scan roots. The account must still enable Open Library in Settings. Existing embedded adapters remain available without this option.

- Server only: `-lua-vm-pool-size 2` sets the total across accounts and sources, range 1–16. VMs are lazy and expire after one idle minute. The 500 ms execution budget includes waiting. Go handles HTTP separately.
- A standalone client with sources has one resident VM. A remote-only client has none. Each request owns its VM exclusively with a fresh environment. Failed states are discarded.
- Place schema 1 `index.json`, `enabled.json` (initially `[]`) and reviewed package files in the directory. Use sibling filenames for the local mirror. Up to 16 source entries are supported. Each entry must declare both `source.search` and `source.metadata`, only `network.host-allowlist`, and the exact SHA-256 of its package. The package ID and version must match the entry.
- Example package, up to 4 KiB

```json
{"ID":"org.example.books","Version":"1.0.0","Connector":"openlibrary","Lua":"return title, first(\"author_name\"), publisher, year"}
```

Set `enabled.json` to `["org.example.books"]` to project the first author. Only one adapter per granted connector (`openlibrary`, `crossref`, `artic`) may be active. A restricted Lua return statement supplies title, author, publisher and year using those variables, `nil`, `field("key")` or `first("key")`. The host preserves IDs, URLs, pagination and rights checks. No new endpoints or arbitrary programs are accepted.

Use immutable filenames. Write each new file first and atomically replace the index last. Keep the reviewed prior files to roll back by restoring their index and selection. Disable by removing the ID from the selection, then remove its entry and file to uninstall. The host checks every two seconds, keeps the previous revision on validation errors and fails closed on invalid startup. In-flight searches finish against the old revision. Their results cannot repopulate the new cache. Installation is operator-managed, separate from the theme UI.
