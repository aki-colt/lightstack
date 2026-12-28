# LightStack · portable library acceptance

These are acceptance criteria for the portable library. The historical React baseline is outside this repository. Verify each claim independently with isolated data. Keep personal catalogs, live sessions and private media out of the test environment.

1. Open a local folder independently of the server. With a remote profile use one authenticated HTTP library in desktop and browser. Do not expose server paths, enable public binding by default or pass credentials to the decoder.
2. Open a video, pause and seek, and verify a valid sidecar against its version. Display metadata, captions and timed comments without requiring an external service. Open a UTF-8 book, advance, reopen and restore its last confirmed position.
3. Start a second session for the same work. Reject writes from the old session even when they have a larger position. Accept an intentional rewind by the new session. Keep other accounts and versions separate.
4. Save the same item to two collections. Confirm removal from just one, verify the other, progress and original bytes. A stale selection must not remove a recreated relationship. UI density belongs to the device.
5. Import a work through the native and Web file pickers. Verify its destination, metadata, private folder links and content after restart. Reject stale or read-only sessions. Revoke a session mid-transfer, retry an identical submission and reject content changes under the same operation ID.
6. Reject incompatible upgrades and recover without losing user data. Verify all storage engines in disposable databases, then independently verify a minimal Linux system without a display or GUI libraries.
7. Keep existing offline utilities for the owner's private transfer. General legacy migration is outside the release scope. Preserve the originals during any transfer, compare the copy and report omissions before cutover.
8. Opt in on a private device. Recover after restart, rotate without extending absolute expiry, reject stale views and revoke only the selected device. Verify Windows credential storage, Web recovery and short sessions separately.
9. Keep external metadata search off until the operator and account opt in. Verify simultaneous results, a single-source request, an independent page change, metadata, validated record links and rejection of stale grants. Never grant Lua access to native or UI operations.

10. Choose two independent folders on the host from Settings. Reject unauthorized browsing and conflicting edits. Remove one without deleting data. Reattach after restart and recover progress, memberships and uploads. The primary profile remains available when a selected directory goes offline.

11. On two different profiles in one browser choose a theme, reload and verify that appearance and collection density are independent. Verify that captions retain contrast.
12. Upload a still GIF, a still WebP and a mixed comic. Check page order, invalid inputs, restart recovery and bookmarks.
13. With the museum catalog enabled, search for a public domain work, preview it without adding it, then explicitly save it to an authorized destination and a private collection. Reject stale images, unknown destinations, cross-account requests and disabled catalogs.

14. Search multiple fields, filter by tag and media type, change sort order and page through the results. Collections must keep their original order.
15. Opt into the library palette, refresh after a version upgrade, reject unreadable colors and restore the built-in theme with the rollback marker. A denied browser storage getter must not block startup.

16. Check a mounted service before sign-in. Reject identity replacement, confirm the account, return to the local profile and clear the previous library from the view.
17. Save a verified result from a filtered catalog page to two folders. Remove only one membership. Verify that opening collections and restarting do not fetch or import the work.
18. Start a museum import explicitly. Inspect the queue, cancel and retry, verify the saved subject labels, then clear the record without changing the imported media.
19. Verify the supported movie profiles through upload, authenticated ranges, restart and actual playback where a decoder is available.
20. Validate packages offline and reject parent redirects, malformed contributions and orphan modules without starting a service or running guest logic.
21. Check resume labels for books, comics and movies in both library and collection rows. Filter by saved positions and check account isolation, restart, rewind, takeover and a failed save.

22. Disable WebGL2 and verify book navigation with Canvas 2D. Check current text and time in the accessibility tree and remove it when leaving. With both renderers blocked or the client missing, offer a keyboard-accessible retry on the same mount.

23. Invite a second account, accept, organize a shared collection, check bookmark visibility and deny edits by a different author. Leave and verify access is revoked. Playback progress must remain private.
24. Switch between English and Simplified Chinese, reload and check preference isolation. Preserve user-provided text and verify the document language against the visible UI.

See the [approved architecture](../openspec/changes/native-desktop-server/proposal.md) for the full product target. Acceptance requires observed results.
