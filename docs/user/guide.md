# Using LightStack

[Start here](../../README.md) · [Server and storage](../operations/server.md)

## Physical folders and works

On macOS and Linux servers, use **Upload** to select media first. Browse a granted writable storage tree, create or enter real folders and select the current directory. Each file keeps its original name and extension unless you supply another name. An existing name is a conflict. An explicit comic conversion produces one CBZ. Batch uploads commit per work. If one fails, earlier successes stay on disk. The Web client also accepts dropped files and supports directory selection in compatible browsers, preserving relative paths for up to 512 supported media files. Creating folders requires both manager and uploader grants.

- **Folders** shows the mounted filesystem under authorized storage roots. Rename and move with **Rename or move**. Destinations must be on the same filesystem and cannot replace existing entries. Hidden, temporary and linked entries are excluded. Folders containing legacy managed objects cannot be moved as a unit.
- **Library** presents works. Local clues such as a parsed year, comic structure, artist separator or adjacent artwork can qualify a scanned item. Other loose watch files remain accessible in the directory. Edit their metadata to organize them. An indexed image or first comic page can serve as artwork. For sibling art use the same stem, `cover` or `folder`.
- **Collections** organizes virtual memberships. A work may appear under several collections without copying its file. Tags are independent of paths. Separate labels with commas and enter multiple tags in the exact filter to require all of them.

Use the app to move indexed media so it can retain work associations. External moves, edits during a move and a crash between filesystem publication and database commit can require reconciliation. Keep backups. Servers without exclusive rename support retain the original managed upload flow.

## Covers and collection names

Select any earlier folder in the path above the collection to jump to it. **All collections** returns to the root, even when a shared folder has several parents.

The count on each collection includes all nested collections. A work counts once per collection even if several paths lead to it. Inside a collection, **Saved here** lists works saved directly there.

The client keeps the last 128 decoded thumbnails in memory. Paging and saving a favorite reuse them. Use **Refresh** to reload changed images. Signing out or changing libraries clears the cache.

Collections may share a name, even under the same parent. Pick an existing collection by its path and, when needed, the short identifier next to its name. Choose **New collection** to create a separate one. Renaming a collection preserves its links and items.

## Filter the library

Search across titles, aliases, authors and tags. Open **Filter and sort** for media types, complete tags and ascending or descending title or year order. Each page renders up to 24 results. Filters use the loaded library and leave collections unchanged. The client warns if some fields are unavailable because metadata is deferred.

## Family and language

Choose English or Simplified Chinese at sign-in or under **Settings → Language**. The browser saves this choice for the site, the desktop client for the OS profile. Save pending edits before switching. Titles, collection names, bookmark contents and custom extension labels stay in the original language.

1. Sign in with separate accounts on the same server. Under **Settings → Family**, create a family and invite another account by name. The recipient can refresh and accept or decline in Settings. Standalone local libraries have no family menu.
2. Each account can belong to one family. The organizer manages invitations and membership, and members can leave. The 16 places include pending invitations. Joining exposes all existing and future collections, saved links and bookmarks to family members.
3. In **Library** or **Collections**, select a member to view and organize their collections. Select **My collections** to switch back. Adding or removing entries changes the selected member's collections. Media files are unaffected. File, scan and upload permissions still belong to the signed-in user.
4. The reader and player list your bookmarks separately from those of other members. Only the author can edit or delete a bookmark. Opening a family bookmark changes only your own progress.
5. Leaving, removal or disbanding blocks future access. Refresh any open views to discard previously displayed data. Each person keeps their own collections and bookmarks. The server still grants media access separately.

## Appearance

Choose system, light or dark under **Settings → Appearance on this device**. The device saves appearance independently from density by account and instance. WebVTT captions and timed comments keep white text on a dark backing.

Open **Settings → Themes → Browse themes** to preview and enable a theme. For offline installation choose **Install from ZIP**, select the theme release asset and choose **Enable**. Themes stay on the desktop or, in a browser, on your server account. [Theme guide](../operations/addons.md).

For an operator palette, place the [example palette](../../internal/extensions/theme.json) in the server or local desktop `-extensions` directory. Refresh and choose **Use library colors** in settings. [Extension guide](../../internal/extensions/README.md).

## Playback controls

Click the picture or press Space or K to play or pause. Click the timeline or drag and release to seek. Left and Right move five seconds, J and L move ten, and 0 through 9 jump to 0% through 90%. Home and End go to the start and end. Returning saves the confirmed position.

Double-click the picture or press F for full screen. Escape exits. Use Up and Down for video volume, M for mute, and the speed menu for 0.5× to 2× playback. Browser and system support varies.

In full screen the picture keeps its original proportions. Controls float over it and hide after 2.5 seconds of playback. Move the mouse or tap the picture to see them again. On a touchscreen, hold the playing picture for about half a second to watch at 2×. Lift your finger to return to your chosen speed.

The Linux desktop requires GTK 4.14 or later for native windows and GStreamer for video playback. Check `gst-inspect-1.0 avdec_h264` and `gst-inspect-1.0 avdec_aac` with the optional tools package. For Debian/Ubuntu, check that `gstreamer1.0-libav` is installed alongside the base and good plugins. Restart after changing plugins. Portable packages rely on the same host runtime. When the backend reports only a generic failure or drops an unsupported audio track, an exact missing codec may be unavailable.

## Reading and bookmarks

Library and collection rows show the last confirmed page or playback time. Use **Filter and sort → Only show works in progress** to limit the list to works with a saved position beyond the beginning. Returning to page one or time zero clears this indicator. Bookmarks remain available. Refresh to see changes from another device.

In a browser, the accessibility tree exposes the current reading page, plain text and a quiet playback timer. The canvas navigation is not yet fully accessible. If loading fails, use **Reload** to retry on the same path.

Choose **Add bookmark** in the reader or player. The editor captures the current page or pauses at the current video time. Choose **Bookmarks** to jump, edit the annotation or confirm deletion. Editing preserves the location. Marks are scoped to one account and edition, independently of automatic resume. You can save 200 per work, with 80 characters for a name and 500 for a description. Named video locations require a readable movie duration.

- Text EPUB uses unencrypted linear UTF-8 XHTML in spine order. Maximum archive and declared expanded size are 64 MiB each, with up to 2,048 entries and 8 MiB of text. Complex styling, embedded audio and fixed layouts are unsupported.
- CBZ displays JPEG, PNG, still GIF and still WebP pages in natural file order. Earlier mixed uploads keep their original pagination. Scanned mixed comics with newly recognized pages receive new version IDs. Supported archives are ordinary single-volume ZIP files up to 512 MiB with at most 4,096 entries and a 512 KiB central directory. Each page is limited to 8 MiB and 12 megapixels with neither dimension above 8,192 pixels.

- Deleting a bookmark keeps an ID receipt to prevent duplicate writes.
- Put UTF-8 subtitles beside the video. For `Film.mp4` or `Film.mkv`, automatic selection prefers `Film.ass`, then a language variant like `Film.zh-CN.ass`, then equivalent WebVTT tracks. Choose **Subtitles** in details or the player to switch, turn off or associate another file from this folder. Refresh after copying new files. Selection is per account and video. Moving the video alone leaves subtitles behind.
- Common ASS styles include available font families, size, bold, italic, colors, approximate outlines, shadow, alignment, margins, line breaks, positioning, motion, fades and overlapping lines. A warning indicates unsupported styling. Embedded fonts, karaoke, drawings, animated transforms, inline style changes and exact libass typography are unsupported. No fonts are fetched. The server sends structured cues and never burns subtitles into video. Codec support still depends on the player.
- Limits per track are 2 MiB and 10,000 ASS events (12 active at once) or 5,000 WebVTT cues. The menu lists up to 128 candidates plus the current choice, prioritizing matches among the first 4,096 candidates. A missing manual choice stays unavailable until restored or changed.
- Optional `Film.mp4.danmaku.json` contains a lowercase `sha256` for the movie and a `comments` array of objects with integer `ms` and plain `text`. Text books are limited to 8 MiB.

## Upload a work

For write access see [upload destinations](../operations/server.md).

- Choose **Batch upload** to pick a folder on your device, then choose where to store it. Expand **Details and collections** to select multiple collections in the tree. Watch the byte counter and progress bar, or cancel the transfer. Works already imported stay in the library.
- Choose one work, or select 2–512 JPEG, PNG, still GIF or still WebP files for one CBZ in the order returned by the picker. Select the destination, confirm the title, expand **Details and collections** for author, year, alias, tags and description. Choose **Upload and import**. All library users can see the work and metadata. Collections are visible to the account and its family.
- Upload up to 4 GiB for a self-contained MP4, M4V, MOV, MKV or WebM movie, 8 MiB for UTF-8 TXT or one still image, 64 MiB for text EPUB and 128 MiB for CBZ or a set of images including archive overhead. The image limits above also apply. Only one import can run at a time, with a 30-minute request limit.
- Use a finished video file with a local video track. MKV and WebM need a finite segment and a declared duration. Fragmented movies, encrypted tracks and references to external media are unsupported. LightStack checks the file structure and plays the original without transcoding. Playback depends on your device's codecs.

## Discover books and papers

External sources are off by default. To offer both catalogs, append `-source openlibrary -source crossref` to the [server or standalone desktop command](../operations/server.md). A remote desktop uses the server's catalog. No request is made on startup.

1. In **Settings → Search sources**, enable one source or use **Enable all**. Accounts have separate selections. **Disable all** cancels the account's pending searches.
2. Open **Discover** and enter a title or keywords. Both enabled catalogs are checked by default. Clear a checkbox to exclude a catalog from this query. Switch results without searching again. Paging and manual retries affect only that catalog.
3. Choose **Details** for bibliographic information and **Open original page** for a validated external record, when present. The original site may redirect to its publisher. The adapters provide metadata only.

Search sends your keywords to the selected [Open Library search API](https://openlibrary.org/dev/docs/api/search) or [Crossref REST API](https://www.crossref.org/documentation/retrieve-metadata/rest-api/). Each catalog allows one in-flight request and at most one start per second, with an eight-second deadline, ten pages of up to ten results, direct HTTPS and no automated retries. Successful responses are cached in memory per account for up to five minutes. Reviewed Lua adapters are embedded in the library host. They have no file access, network client or UI bridge.

## Discover public domain artwork

In **Details**, choose **Save original link** to keep an online reference in the same collections as local files. The server verifies the selected result against your recent search. An expired selection requires a new search. Opening **Collections** reads the saved metadata offline. Only **Open original page** visits the source. Store up to 256 distinct links per account. Removing one membership keeps other folders and local files intact.

Choose **Filter and sort page** to order the current source page by title or year. When the source supplies subject labels, select an exact tag or inspect them in **Details**. Filters reset on a source or page change and issue no network requests. There is no view-count sort for catalogs without this data.

Append `-source artic` to the server or standalone desktop command. Enable the Art Institute of Chicago in **Settings → Search sources**. Search for a work or artist such as `Water Lilies Claude Monet` in **Discover**. Choose **Details → Preview image**. Search and preview leave the library unchanged. With upload rights, choose a destination and an optional collection, then click **Download to library**. All library users can see imported works.

Only results marked public domain by the [museum API](https://api.artic.edu/docs/) with a valid image ID are shown. The operator retrieves an 843-pixel-wide JPEG from the official IIIF service. Search again if the account's five-minute result expires or changes. **Downloads** shows your queue. Use **Cancel download** for unfinished jobs, **Retry** after cancellation or failure, or **Clear history** to remove a finished record without deleting the file. Check the queue before submitting a second request. Each library runs one job at a time with up to 32 records per account and 256 total. Signing out cancels pending work from that login. Restarting the process discards the queue and keeps committed imports.

## Remember a device

Select **Remember this device for 30 days** on a private device and optionally give it a name. On startup the client tries the current session, then a remembered login. If the session expires while working, select **Use remembered device**. A successful renewal rotates the credential and keeps the original 30-day deadline. Sign in again after that deadline.

- **Settings → Manage devices** lists this account's remembered devices. Select **Revoke** and confirm to stop a device's session and future renewals. Signing out online also revokes this device. If offline, confirm revocation on a connected device. The browser cannot clear HttpOnly cookies while disconnected.
- Windows uses Credential Manager for the most recent remembered login per server address and mount. Browsers rely on HttpOnly cookies. Other native systems and Windows without the vault use memory only. Use one server process per profile, a stable account key and a persistent database. Use TLS through to the backend for remote device operations. Only loopback permits HTTP. Use a dedicated hostname since browser cookies span ports.
