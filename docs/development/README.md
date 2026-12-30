# Developing LightStack

[Installation](../operations/install.md) · [CLI reference](../user/cli.md) · [Extension guide](../../internal/extensions/README.md)

Use Go 1.27.5, Node.js 22 for the shell tests and the OpenSpec CLI for specification checks. Run from the source root with disposable libraries. Keep personal paths, keys, accounts, logs and media out of fixtures, issues and screenshots.

## Build from source

Run `go run ./cmd/bundle -component both` to build the desktop, CLI, server and Web client for your machine. Use `client` or `server` to build a single component. Choose a fresh output directory with `-out` for repeated builds.

The combined package is in `out/lightstack-<os>-<arch>`. Keep `web/` beside the server executable. Follow the [startup guide](../operations/server.md) to open a local folder or connect to a server.

## Build installers locally

Use Python 3.9+ and the packaging tools for your host. Linux requires `dpkg-deb`, macOS requires `pkgbuild`, `productbuild` and `pkgutil`, and Windows requires Inno Setup 6 on PATH and a Python build matching the host architecture.

Start from a clean Git checkout. Run `go env GOOS GOARCH` and use the matching target, such as `darwin-arm64` for Apple silicon. The supported combinations are `linux`, `darwin` and `windows` with `amd64` or `arm64`. Use a fresh version identifier for each build.

```sh
python3 -B scripts/test_release.py
python3 -B scripts/release.py build darwin-arm64 v0.0.0-local.1
```

The script builds Client, Server and combined packages, checks their contents, and writes archives, installers and checksums to `out/assets`. It does not publish a release. On Windows, use `python` if that is the name of your interpreter.

## Contribute

1. Check the [change records](../../openspec/changes). Capture the behavior and failure cases in a proposal and scenarios. Keep decisions and task lists with their change.
2. Write a failing test, make the smallest behavior change and run the relevant tests. Keep Go tests beside their package. Exercise the packaged entry point separately.
3. Include the reproduction steps, platform, results and untested cases in the pull request. Update both languages for user-facing changes.

```sh
go mod verify
go test -count=1 ./...
go vet ./...
node --test web/shell_test.cjs
openspec validate --all --strict
```

Set `LIGHTSTACK_TEST_POSTGRES` and `LIGHTSTACK_TEST_MARIADB` only for dedicated, disposable databases. Run `go test -count=1 -v ./internal/store` and inspect skips. Without these variables the network engine tests are skipped.

On macOS, Go's default temporary root may pass through a symlink such as /var. The watched-directory tests deliberately reject symlink ancestors. Set `GOTMPDIR` to an existing physical directory (for example, `export GOTMPDIR="$(cd "$TMPDIR" && pwd -P)"`) before running the tests. Keep security checks enabled.

## Translations

To add a language, copy `internal/locale/messages/en.json` into that directory under a BCP 47 tag, set `language.name`, translate the values and preserve all formatting arguments. Run `go test ./internal/locale ./cmd/desktop` and rebuild. The client discovers catalogs at build time.

## Where to make changes

| Change | Start here |
| --- | --- |
| Desktop and browser UI | Edit `cmd/desktop` and check both the native and WebAssembly builds. |
| Shared library behavior | Update `internal/app` and its tests. Keep permission checks here for both local and remote clients. |
| API changes | Check the command and reply types in `internal/wire` and update `internal/transport` and `internal/client` together. |
| Themes and menu actions | Start with the [extension examples](../../internal/extensions/README.md) and run the offline package check. |
| Catalog adapters | See `internal/sources` and use local fixtures to test searches. |
