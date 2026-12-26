## Why
A login password is user input. A byte-length policy from the account configuration has also been applied to device recovery. A persistent installation needs a way to avoid storing a reusable password.

## What Changes
- Accept nonempty passwords for startup, login and renewal without changing the HTTP fields or removing authentication.
- Support offline creation of salted verifier records with independent signing keys. Retain the previous string configuration and its existing device signatures.
- Keep secrets out of arguments, output, logs, the library database and client-facing metadata.
