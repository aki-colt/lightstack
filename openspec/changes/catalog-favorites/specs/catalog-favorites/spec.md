## ADDED Requirements

### Requirement: Save an online work
The service SHALL accept only a verified selection from a fresh account-scoped result of a currently enabled catalog and SHALL NOT download media when saving.

#### Scenario: Another result at the same position
- **WHEN** a result is expired, missing, belongs to another account, or no longer has the selected details URL
- **THEN** the service rejects the selection without fetching the URL or changing any membership

#### Scenario: One collection system
- **WHEN** a user saves one link in two folders and removes the first membership through the collection menu
- **THEN** the second folder still contains the original link and local editions remain unchanged

#### Scenario: Source later disabled
- **WHEN** a source is turned off or the service restarts
- **THEN** the account can still see the saved details in its folders and no request is sent to the source by opening the collection
