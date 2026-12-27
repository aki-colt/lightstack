## Why
A long legacy video read cannot be distinguished from an idle or stuck watcher in the current logs.

## What Changes
Emit bounded structured scan timing and read counters without file names or credentials.

## Impact
Server stderr, Go scan instrumentation and operational documentation.
