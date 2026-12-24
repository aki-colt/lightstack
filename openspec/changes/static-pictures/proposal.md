## Why

Common static WebP and GIF images should work as standalone pictures and as comic pages without conversion or losing frames.

## What Changes

- Recognize static WebP and single-frame GIF in scans, uploads, generated comics and existing CBZ archives. Update both MyGo file pickers.
- Validate the container, declared dimensions, extension and pixel data. Reject animated GIF and WebP before decoding a first frame.
- Preserve the existing upload, image and archive budgets. Use the existing Go image module.

## Impact

No changes to storage schema, API or permissions. Multi-frame images and animated playback remain outside the scope of the static viewer.
