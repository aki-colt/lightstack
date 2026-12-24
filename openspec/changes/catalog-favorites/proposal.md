## Why
A reader may want to keep a catalog reference without downloading a copy. Online works and local editions belong in the same private folders.

## What Changes
- Save the original details link and bounded attribution metadata from a fresh search result, using the existing account and folder relationship.
- Open a saved detail only on explicit request. Do not query the catalog when listing a folder.
- Keep the original media, other relationships and other accounts untouched on unlink.

## Impact
Schema 12 adds per-account catalog metadata. The host limits an account to 256 different references. Existing media and saved positions keep their own IDs.
