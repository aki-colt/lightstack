## ADDED Requirements
### Requirement: Scan diagnostics
The service SHALL distinguish incremental checks from full compatibility reads.
#### Scenario: An unchanged root
- **WHEN** a background scan finishes
- **THEN** report reuse, zero media reads and zero index mutations without exposing names
#### Scenario: Slow compatibility scan
- **WHEN** legacy IDs require full video digests
- **THEN** record hash bytes and time separately and periodically report progress
