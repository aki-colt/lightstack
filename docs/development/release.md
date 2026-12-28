# Release rehearsal

Use a clean checkout and an empty output directory. These steps prepare a candidate and do not publish it.

1. Record the commit, supported targets, dependency versions, change notes, known gaps and rollback path. Review open tasks in the [runtime](../../openspec/changes/native-desktop-server/tasks.md), [library](../../openspec/changes/portable-library/tasks.md) and [connection](../../openspec/changes/desktop-connections/tasks.md) proposals. Use the [development checks](README.md) and [acceptance criteria](../PRD.md).
2. Review all reachable history, identities, fixtures, ignored files and staged artifacts for secrets, private endpoints and personal material. Keep the build tree separate from test state. Check permission to redistribute each asset and dependency, refresh [notices](../../NOTICE.md), verify matching source availability and review vulnerability reports.
3. Build each intended target. The bundler accepts macOS (`darwin`), Linux and Windows for amd64 and arm64. From the project root run the following for each selected pair. The additional copy step includes the guides and referenced design records because the bundler copies only a subset. Review the files before archiving.

```sh
os=darwin
arch=arm64
go run ./cmd/bundle -os "$os" -arch "$arch"
pkg="out/lightstack-$os-$arch"
git archive HEAD docs openspec | tar -xf - -C "$pkg"
```

4. Test a disposable copy on each target. Use `./desktop --help` and `./server --help` (Windows uses `.exe`). These are portable executables. There is no PATH installer, standalone remote console client or built-in version flag. Record the source revision separately. Check `./server -check-extensions internal/extensions`, then follow the [quick start](../../README.md).
5. Verify login, static resources, range requests and a private replay session. Test loopback and a mounted HTTPS service. Verify native playback, keyboard and accessibility on the intended OS. Check Linux server startup without a GUI and verify database upgrades and rollback on disposable copies. Cross-compilation alone cannot establish runtime support.
6. Audit final contents against a clean file list. Include LICENSE, NOTICE.md, the full notices including the browser copy and the matching Go loader. Never distribute account files, credentials, test state, media or application logs. Decide signing, notarization and distribution formats before generating checksums for the final artifacts.
