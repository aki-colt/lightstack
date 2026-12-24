## ADDED Requirements

### Requirement: Explicit account-scoped artwork jobs

The library SHALL queue only explicit submissions from a permitted uploader to an allowed destination with the approved museum source enabled. The worker SHALL repeat authorization and use the same account-bound search hit, retrieval limits, metadata validation and durable operation receipt as an interactive import.

#### Scenario: Authorized import

- **WHEN** a signed-in uploader adds a selected public domain search hit and the request returns
- **THEN** the worker may continue after request completion, checks the cached result at execution and reports a committed item without using the display label as metadata.

#### Scenario: Duplicate or altered operation

- **WHEN** an account resubmits an operation retained in the queue
- **THEN** the host returns that job for an identical selection and rejects changed import parameters.

#### Scenario: Foreign account

- **WHEN** another account lists jobs or attempts an action using the job identifier
- **THEN** the host discloses no foreign job and permits no modification.

### Requirement: Bounded lifetime and user control

The host SHALL run at most one job per library, retain at most 32 jobs per account and 256 total, list newest first, and retry only by explicit request. Failed and canceled tasks may be retried after renewed authorization. The host SHALL limit clearing to terminal records and leave library files and receipts intact.

#### Scenario: Cancellation and revocation

- **WHEN** the user cancels a job, its initiating session ends, or the account loses the source grant
- **THEN** the host cancels affected pending work, interrupts active retrieval and preserves any already committed import.

#### Scenario: Failed selection

- **WHEN** the approved search result is missing, mismatched or expired
- **THEN** the job fails without substituting a search or automatically retrying, and the task list omits private errors.

#### Scenario: Shutdown

- **WHEN** the host closes with outstanding work
- **THEN** it stops admission, interrupts execution, waits before closing storage, and starts the next process with an empty task list.
