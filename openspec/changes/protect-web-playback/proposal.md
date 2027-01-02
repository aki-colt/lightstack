## Why
A Windows browser may terminate inside a system audio decoder before reporting a media error. MP4 files with AAC-LC 7.1 described by a program configuration element need a preflight decision.

## What Changes
Probe bounded track metadata on explicit playback. For the observed risk on Windows Web, request a video-only representation before creating a decoder. Hide the audio track headers without moving offsets or changing the stored media. Keep captions, seek, progress and other clients intact. Explain the missing audio and classify browser media errors when available.
