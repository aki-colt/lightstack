## 1. Product identity
- [x] 1.1 Test the shell and static route under both mounts
- [x] 1.2 Share the text-free mark in the app, Web package and README files
- [x] 1.3 Verify the packaged client and run regression tests

## Verification

The package served the SVG from a nested mount. Chromium verified the title, favicon link, decoded startup image and login header. Both static mount tests and the Web shell suite passed.
