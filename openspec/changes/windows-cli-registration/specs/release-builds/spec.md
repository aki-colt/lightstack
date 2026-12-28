## ADDED Requirements

### Requirement: Native Windows command registration
The Windows installer SHALL manage the selected Client command in user PATH without running PowerShell scripts or modifying execution policy.

#### Scenario: Script execution is restricted
- **WHEN** a Client is installed with command registration selected
- **THEN** a fresh shell resolves the installed CLI from outside the install directory and reinstall does not duplicate it.

#### Scenario: Existing command
- **WHEN** another lightstack command exists
- **THEN** its resolution and user PATH remain unchanged.

#### Scenario: Removal
- **WHEN** the user opts out or uninstalls
- **THEN** remove only the owned entry and keep the original registry type, unrelated entries and application data.
