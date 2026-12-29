# Release rehearsal

Use a clean checkout with Go 1.27.5, Python 3.9+, Node.js 22.20+ and OpenSpec 2.4.2. Review [installation](../operations/install.md), [development checks](README.md), [product criteria](../PRD.md) and [third-party notices](../../NOTICE.md). Review reachable history, author identities, fixtures, ignored files, redistribution rights and dependency advisories. Verify source availability. Keep test data, account files and private material out of packages.

## Local dry run

From the repository root run the following for the matching host. Use a new prerelease identifier each time. No tag or network publication is needed.

```sh
python3 -B scripts/test_release.py
python3 -B scripts/release.py build darwin-arm64 v0.0.0-rehearsal.1
```

Targets are linux, darwin and windows with amd64 and arm64. Linux needs dpkg-deb, macOS needs pkgbuild, productbuild and pkgutil. Windows needs Inno Setup 6 on PATH and Python on the same architecture. Check native architecture via `go env GOOS GOARCH`. Unset cross-build overrides.

The script builds Client, Server and Both, checks component contents, records build.json, archives clean program directories, then runs the installed command checks in `scripts/check_cli.py` from the source tree using disposable accounts. It builds native installers and hashes the result. Outputs live under `out/assets`. For a quick unpackaged build use `go run ./cmd/bundle -component client` or `-component server`. Supply `-version` to label the CLI. The original server and desktop use `--help` and have no version switch.

Windows CI also runs `python scripts/check_windows.py SETUP.exe amd64 --disposable-user` (or `arm64`) before uploading assets. This test installs real programs, registers the current user's CLI and uninstalls the application. Run only in a clean disposable Windows profile. It checks the default, repeated setup, opt-out, a conflicting command, component selection and restoration of the original registry values. Verify native playback separately.

For a six-target rehearsal collect only the assets for one version into a clean directory. Run `python3 -B scripts/release.py verify DIRECTORY VERSION`. Recheck native graphics and decoding, headless startup, mounted HTTPS, rollback, installer removal and path conflicts on each target. A green compile or simulated test does not establish runtime support.

## GitHub Actions

The source workflow `.github/workflows/release.yml` runs on branch pushes, pull requests, manual dispatch and version tag pushes. Dispatch is a non-publishing rehearsal, including when a tag is selected. Use a full rerun to collect all six artifacts from the same attempt. The jobs require the [standard native runner labels](https://docs.github.com/en/actions/reference/runners/github-hosted-runners), supported architecture-specific tools and available Actions minutes.

Only after owner approval and a successful rehearsal, review the exact main commit, update [change notes](../../CHANGELOG.md), and sign or annotate a new tag. Example for an approved release candidate only:

```sh
git tag -a v1.2.3-rc.1 -m "LightStack release candidate" APPROVED_COMMIT
git push origin refs/tags/v1.2.3-rc.1
```

Use `X.Y.Z` or `vX.Y.Z` with an optional validated prerelease suffix. Choose one spelling per release. No build metadata. Only the publication job can write. It requires the complete matrix and matching checksums, uses [gh release create](https://cli.github.com/manual/gh_release_create) with an existing tag, stages a draft and marks prereleases. A failed upload may leave a draft. Inspect it before retrying. Do not replace tags or overwrite existing assets. This pipeline produces unsigned, unnotarized candidates. Checksums verify bytes, not publisher identity. Require a separate signing and trust review before a general release.
