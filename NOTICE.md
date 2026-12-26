# Lightstack notices

Lightstack is distributed under the [project MIT license](LICENSE). Third-party libraries and data retain their own licenses. [THIRD-PARTY.txt](third_party/notices/THIRD-PARTY.txt) includes license texts, copyright notices and source availability. Keep it with the desktop, server and Web distributions.

## MPL 2.0 source availability

The desktop and server use the unmodified [Go MySQL driver v1.11.0 source archive](https://proxy.golang.org/github.com/go-sql-driver/mysql/@v/v1.11.0.zip). MyGo includes generated tables from the [Public Suffix List source at revision d6c92f1](https://raw.githubusercontent.com/publicsuffix/list/d6c92f1bbb7433e5db7b8405c25d4035fb8ff376/public_suffix_list.dat). See the [MyGo v1.0.0-beta.15 module](https://proxy.golang.org/github.com/egoist/mygo/@v/v1.0.0-beta.15.zip) for the packaged tables and corresponding Go sources. The driver and the list remain available under [MPL 2.0](https://www.mozilla.org/en-US/MPL/2.0/). These links provide corresponding source at no charge. When changing a covered component, provide the matching source including modifications and update the links before distribution.

## Dependency inventory

This inventory covers Go 1.27.5 and the union of native desktop, headless server and js/wasm client dependency graphs. Of the 26 pinned modules, 24 occur in the release build graphs. The MyGo updater dependencies marked optional are absent from the default builds. Target families include platform-specific dependencies. The Go runtime, standard library and matching wasm_exec.js are covered by the Go notices. Browser code uses the Go loader directly.

| Module | Version | Primary terms | Target family |
| --- | --- | --- | --- |
| github.com/egoist/mygo | v1.0.0-beta.15 | MIT + embedded components | desktop, Web |
| github.com/go-sql-driver/mysql | v1.11.0 | MPL-2.0 | desktop, server |
| github.com/jackc/pgx/v5 | v5.13.0 | MIT | desktop, server |
| github.com/tetratelabs/wazero | v1.12.0 | Apache-2.0 | desktop, server |
| github.com/yuin/gopher-lua | v1.1.2 | MIT | desktop, server |
| modernc.org/sqlite | v1.64.0 | BSD-3-Clause + upstream notices | desktop, server |
| filippo.io/edwards25519 | v1.2.0 | BSD-3-Clause | desktop, server |
| github.com/cloudflare/circl | v1.6.2 | BSD-3-Clause | optional desktop (mygo_updates_pq) |
| github.com/icza/bitio | v1.1.0 | Apache-2.0 | desktop |
| github.com/jfreymuth/oggvorbis | v1.0.6 | MIT | desktop |
| github.com/mewkiz/flac | v1.0.14 | Unlicense | desktop |
| github.com/mewkiz/pkg | v0.0.0-20250417130911-3f050ff8c56d | Unlicense | desktop |
| github.com/mewpkg/term | v0.0.0-20241026122259-37a80af23985 | Unlicense | desktop |
| github.com/tphakala/go-mp3 | v0.4.0 | MIT | desktop |
| github.com/tphakala/simd | v1.16.0 | MIT | desktop |
| github.com/dustin/go-humanize | v1.1.0 | MIT | desktop, server |
| github.com/ebitengine/purego | v0.11.1 | Apache-2.0 | desktop |
| github.com/go-text/typesetting | v0.3.5 | Unlicense OR BSD-3-Clause | desktop, Web |
| github.com/google/uuid | v1.6.0 | BSD-3-Clause | desktop, server |
| github.com/jackc/pgpassfile | v1.0.0 | MIT | desktop, server |
| github.com/jackc/pgservicefile | v0.0.0-20240606120523-5a60cdf6a761 | MIT | desktop, server |
| github.com/jackc/puddle/v2 | v2.2.3 | MIT | desktop, server |
| github.com/mattn/go-isatty | v0.0.24 | MIT | desktop, server |
| github.com/ncruces/go-strftime | v1.1.0 | MIT | desktop, server |
| github.com/remyoudompheng/bigfft | v0.0.0-20230129092748-24d4a6f8daec | BSD-3-Clause | desktop, server |
| golang.org/x/crypto | v0.57.0 | BSD-3-Clause | server, optional desktop (mygo_updates_pq) |
| golang.org/x/image | v0.46.0 | BSD-3-Clause | desktop |
| golang.org/x/sync | v0.24.0 | BSD-3-Clause | desktop, server |
| golang.org/x/sys | v0.50.0 | BSD-3-Clause | desktop, server |
| golang.org/x/text | v0.43.0 | BSD-3-Clause | desktop, server, Web |
| modernc.org/libc | v1.80.1 | BSD-3-Clause + upstream notices | desktop, server |
| modernc.org/mathutil | v1.7.1 | BSD-3-Clause | desktop, server |
| modernc.org/memory | v1.12.1 | BSD-3-Clause | desktop, server |

The full text file includes the separate wazero NOTICE, MyGo shader and public suffix attributions, Unicode data terms, Go runtime notices and inherited notices from the modernc libraries. Some included acknowledgements cover optional components. This product includes software developed by the University of California, Berkeley and its contributors.

## Distribution checklist

- Ship LICENSE, NOTICE.md and third_party/notices/THIRD-PARTY.txt together. Make the same full text available beside the browser application, including at a reverse-proxy mount prefix.
- Recheck go.mod, go.sum, module checksums and the actual compiled dependency graph whenever dependencies, platform targets or build tags change. Verify the source links against the exact release, retain corresponding source, and include upstream license and copyright notices.
- System graphics, fonts, media frameworks, database servers, other external tools and user media are outside this inventory. Review their licenses separately before bundling any of them. No third-party extension marketplace packages are included.
