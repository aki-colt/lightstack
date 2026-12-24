## Why

Readers keep self-contained movies in several common containers. The library should preserve each original and expose its declared duration for resume and bookmarks.

## What Changes

- Accept bounded WebM and Matroska files and compatible QuickTime MOV and MP4-family M4V files. Use the existing single-file upload flow and streaming controls.
- Check the new formats during scanning and import. Require a supported container profile, video track, local payload and bounded duration. Reject external references, protected tracks and unsupported layouts.
- Keep byte ranges and the original media type. Playback still depends on the system decoder or browser.

## Impact

No schema changes, new runtime dependencies, transcoding, downloads or media migration. FFmpeg is an optional test tool for generated silent video only. See the [Matroska element definitions](https://www.matroska.org/technical/elements.html) for the segment and track structure.

## Supported profiles

- WebM and Matroska require a finite segment, declared duration, up to 32 tracks and a nonempty video block. The parser visits at most four million elements. Lacing, chapter trees, attachments, track encodings, virtual tracks and linked segments are excluded. WebM accepts VP8, VP9 and AV1. Matroska also accepts AVC, HEVC, MPEG-4 ASP and MPEG-2 video.
- MOV requires the QuickTime brand and a compatible sample table. M4V requires an MP4-family container. Elementary streams, fragmented movies, external references and encrypted tracks are unsupported. Existing MP4 scans retain their permissive indexing behavior.
- The service sets `video/webm`, [`video/matroska`](https://www.iana.org/assignments/media-types/video/matroska), `video/quicktime` or `video/mp4` on the existing stream endpoint. It checks container structure without decoding frames.
