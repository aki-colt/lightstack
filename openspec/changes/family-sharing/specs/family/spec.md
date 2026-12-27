## ADDED Requirements

### Requirement: Explicit household membership
A library SHALL support one family per account, creation, an invitation to another account, acceptance, rejection, cancellation, leaving and removal.

#### Scenario: An invitation is pending
- **WHEN** a signed-in account invites another server account
- **THEN** neither receives shared content until the recipient accepts the matching invitation

#### Scenario: Family browsing
- **WHEN** two members share a family
- **THEN** both can browse all member collections including nested folders and future saves without duplicating media
- **AND** a member can view and jump to a peer bookmark, but only its author can change or delete it
- **AND** resuming playback and reading uses only the signed-in account

#### Scenario: Revocation
- **WHEN** membership ends
- **THEN** access to the former member's collections and bookmarks ends without deleting personal data or changing disk permissions
