## Why
A canvas alone does not expose a page or playback position to browser assistive technology. Startup must also leave a useful path to retry when a resource fails.

## What Changes
- Publish the active reader page and text or video timer through native browser semantics driven by the existing Go view.
- Clear stale semantics on navigation and session loss. Avoid live announcements for every frame.
- Preserve the MyGo software drawing path when WebGL2 is absent. Offer a keyboard-accessible retry if startup fails.

## Impact
No additional interface framework, HTTP operation or persistent data. This exposes reading status, not full accessibility for the rest of the canvas controls.
