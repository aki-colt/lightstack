## Decisions

Use a catalog separate from the theme repository, with stable IDs, release metadata, preview and package hashes. Resolve only bounded relative filenames in an approved static directory. The host can mirror independent package files beside the index without putting them in its source repository. Disable redirects and never send account data. Treat previews and JSON packages as untrusted data.

The client verifies identity and bytes against the displayed revision, persists an atomic device-scoped snapshot, and keeps one previous version for explicit rollback. Limit JPEG size and dimensions. Never unpack archives, execute code, or overlay the reader or video. Each installed theme can be removed offline. Restoring defaults keeps the selection of light or dark mode.

## Constraints

This preview trusts the configured publisher and its connection. Checksums do not authenticate a malicious index. Public distribution requires ownership review and signed metadata. Source plugins stay outside the installer.
