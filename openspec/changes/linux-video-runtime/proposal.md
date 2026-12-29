## Why
A clean Linux desktop could play VP8 yet fail H.264/AAC because the Client package declared no GStreamer dependencies. The player discarded diagnostic details.

## What Changes
Require playback, demux and libav plugins for Debian Client packages, distinguish missing decoders from unrelated failures, and verify dependencies and real decoding in a disposable environment.

## Impact
Only the desktop gains runtime requirements. Server, Web, authentication and media files are unchanged.
