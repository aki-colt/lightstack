## Why
The Linux desktop uses MyGo native windows. MyGo v1.0.0-beta.15's cmd/mygo/deb.go requires libgtk-4-1 (>= 4.14). The custom Client package omitted GTK, and the previous clean Ubuntu package check only verified the desktop executable and decoders.

## What Changes
Require the GTK runtime for the Debian Client. Verify the installed package version and shared library before installing diagnostic tools. Check the Server phase for desktop and media dependencies.

## Impact
Linux Client packaging only. No new WebView dependency, service startup or system configuration changes.
