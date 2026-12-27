## 1. Collection navigation
- [x] 1.1 Cover shared subfolders, cross-level jumps and returning to root
- [x] 1.2 Render a keyboard-accessible wrapping path
- [x] 1.3 Check the packaged Web client on wide and narrow screens

## Verification

MyGo tests navigated a shared folder through the second parent without edits. Chromium at 1280×800 and 390×820 opened a shared grandchild and jumped two levels in one action. A touch event on a wrapped path returned to the selected ancestor.
