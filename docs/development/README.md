# Developing LightStack

[Architecture](../architecture/README.md) · [Acceptance criteria](../PRD.md) · [Management scenarios](management-acceptance.md) · [Release checks](release.md)

Use Go 1.27.5, Node.js 22 for the shell tests and the OpenSpec CLI for specification checks. Run from the source root with disposable libraries. Keep personal paths, keys, accounts, logs and media out of fixtures, issues and screenshots.

## Build from source

Run `go run ./cmd/bundle -component both` to build the desktop, CLI, server and Web client for your machine. Use `client` or `server` to build a single component. Choose a fresh output directory with `-out` for repeated builds.

The combined package is in `out/lightstack-<os>-<arch>`. Keep `web/` beside the server executable. See [running LightStack](../operations/server.md) and [building installers](release.md).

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

## Where to look

| Change | First reference |
| --- | --- |
| Account scope and sharing | [Family](../../openspec/changes/family-sharing/proposal.md) and [remembered devices](../../openspec/changes/remembered-devices/design.md) |
| Folder interactions | [Explorer](../../openspec/changes/explorer-navigation/design.md) and [physical media](../../openspec/changes/physical-media/proposal.md) |
| Formats and playback | [Movies](../../openspec/changes/movie-formats/proposal.md) and [reading](../../openspec/changes/reading-and-bookmarks/proposal.md) |
| Extensions and catalogs | [Validation](../../openspec/changes/extension-validator/proposal.md) and [providers](../../openspec/changes/catalog-providers/proposal.md) |
