## Why

Finding works in a large collection should not require knowing an exact title or rendering every item. The library projection already includes descriptive fields and an indication of missing detail.

## What Changes

- Keep keyword search visible. Put exact tag, media type and title or year ordering in a collapsed panel shared by native and Web.
- Filter a local snapshot without modifying its ordering, calling external providers, or changing favorites. Bound the number of row views per page.
- Explain partial matches when deferred metadata is relevant.

## Impact

Only the resource-library tab changes. User choices are local to the current view and never written to account preferences. The server still returns its existing catalog snapshot.
