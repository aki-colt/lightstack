## Why
Restoring a position works after opening a work. A reader also needs to recognize the position while choosing the next work.

## What Changes
- Show confirmed offsets for videos and page numbers for comics and books in the library and collection rows.
- Offer an optional filter for works with a saved position beyond the beginning.
- Reuse the current account and item-version progress without claiming a new writer or inferring completion.

## Impact
The existing SQL progress table is sufficient. The optional wire field also works with clients without visible progress indicators.
