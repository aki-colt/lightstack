## 1. Player
- [x] 1.1 Test seek bounds and shortcuts
- [x] 1.2 Implement direct playback and timeline
- [x] 1.3 Verify seeking, resuming and narrow playback with silent video

## Verification
- Chromium on an isolated loopback server and a generated silent 60-second H.264 clip. Verified HTTP 206, keyboard toggling, click and drag seek, picture click, double-click fullscreen, F and Escape, speed selection, text input and resume after reopening. At 390 × 820 tested a touch seek and layout.
- With playback paused, 5, Left, L, Right and J produced 30, 25, 35, 40 and 30 seconds. Dragging issued one confirmed save after release.
- Go tests, vet and race runs covering desktop, app, media, store and transport passed. Physical mobile devices, audible output and native windows were not exercised.
