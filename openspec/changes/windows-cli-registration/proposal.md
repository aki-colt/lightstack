## Why
The Windows setup can succeed without registering the CLI when Windows PowerShell script execution is restricted.

## What Changes
Register the selected Client directly in the per-user installer. Leave system policy, the portable helper and server binaries unchanged. Add a disposable Windows installation gate.

## Impact
Only Windows packaging and its tests change. Existing managed registrations remain recognizable.
