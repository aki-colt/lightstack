## 1. Interaction
- [x] 1.1 Study a clickable prototype
- [x] 1.2 Add regression tests before client changes
- [x] 1.3 Implement navigation, listing and folder picker
- [x] 1.4 Check isolated desktop and narrow browser flows

## Acceptance

Isolated arm64 server and MyGo Web under /lightstack/ on loopback. Chromium at 1280 × 800 and 390 × 820 with touch emulation. Generated silent WAV and short text only.

- Selected rows, right click, Shift+F10, F2, Escape, Enter, selecting the stem of a filename, nested folder drag target, clickable parent, history, opening the reader, touch menu and tab switch.
- Selected a local document, made two nested folders in the destination picker, uploaded the original file and checked its physical path.
- Created three collections, saved a work, dragged to another collection and edited metadata. Searched by tag. Reopened the same isolated database. Verified one work card for two memberships and removal of just the second selected relationship.
- Go tests and vet passed. Race tests covered app, media, store and transport. No graphical native session or physical mobile device was used.
