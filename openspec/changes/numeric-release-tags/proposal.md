## Why
The first public release uses the exact tag `0.0.1`. The current workflow ignores it and native installers discard its first digit.

## What Changes
Accept strict semantic versions with or without a leading v. Preserve the Git tag in artifact names and build metadata. Keep the existing validation, six native builds and checksum gates.

## Impact
Only release automation, packaging and release documentation change.
