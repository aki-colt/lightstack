## Session design

The active deployment is one server process per library and mount. Access sessions and stream cancellation contexts live in this process only. Running independent replicas against the same SQL tables would require distributed revocation and admission control before it could offer these guarantees. A server restart drops all access sessions, but can restore an explicitly remembered device.

### HTTP contract

All requests below are POSTs under the configured `api/v1/` mount with `X-Lightstack: 1`. Standard same-origin checks apply. The actual TLS connection is required for remembered login, renewal and device management except when both the origin host and the peer are local. Forwarded headers do not authorize credentials.

- `login` accepts the existing account and key plus optional `Remember` and `DeviceName`. Login is short-lived by default. A successful account switch retires the device previously present in this cookie jar. A failed SQL transaction leaves it in place.
- `refresh` consumes the HttpOnly refresh cookie and rotates both cookies and the view ID. A new window may resume without a view after trying the normal library operation. An existing window sends its last view in `X-Lightstack-View` even after access expiry. Clients serialize transitions across tabs or processes and never silently replay failed writes.
- `devices` lists this account's remembered devices. `devices/revoke` takes `{"ID":"…"}` and returns the remaining list or clears both cookies for the current device. Both require the current view.
- `logout` revokes the current device and clears both cookies. A known view also allows logout after access expires while the refresh cookie is still valid. Browser streams include their view in the query and recheck cancellation between reads.

The login, resume and library replies identify the account and view. A remembered device also has a public device ID and an absolute Unix expiry in seconds. No bearer value is returned in JSON. The access cookie uses the configured mount and lasts at most 12 hours. The refresh cookie is restricted to that mount's API and expires at most 30 days after enrollment. Both cookies are host-only, HttpOnly, SameSite Strict and Secure on TLS. Cookie paths separate mounted instances operationally. Untrusted applications must use different origins.

### Rotation and failure handling

Schema v7 persists a library-and-mount scope, opaque account identity, device ID, user-visible name, timestamps and SHA-256 digests of the latest refresh cookie and view. Each random generation includes an HMAC bound to the account key, principal and mount. Renewals use a SQL compare-and-swap without extending expiry. Reusing an authentic retired generation revokes the family, including current access streams. A guessed token with a known device ID cannot revoke it. An account key change invalidates the prior signature. Old entries are removed when presented, explicitly revoked or cleaned up on enrollment after expiry.

An interrupted renewal can leave the client with an obsolete token. There is deliberately no grace window. Reauthenticate with the account key if recovery fails. The current limit is 64 remembered devices per account per mount and 512 active sessions per server handler. Revocation cancels the affected server context. Data already buffered by a player cannot be recalled.

Windows clients use the current user's local Credential Manager for the refresh value only. Browsers rely on HttpOnly cookies. Other native systems must offer ordinary sessions until they have an appropriate credential store.
