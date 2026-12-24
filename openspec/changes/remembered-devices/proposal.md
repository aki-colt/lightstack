## Why

Remote clients should be able to resume a trusted device after closing the application without retaining the account key. Shared browsers must retain a short-session option.

## What Changes

- Add optional 30-day device credentials alongside existing 12-hour access sessions.
- Rotate credentials on explicit resume and offer account-scoped device listing and revocation.
- Preserve the local desktop workflow, existing login payload and server mount boundaries.

## Capabilities

### New Capabilities

- `remembered-devices` covers the session lifecycle for Web and native clients.

## Impact

Adds an additive SQL migration and authenticated HTTP operations. Existing NAS deployments and user data remain untouched.
