## 1. Delivery
- [x] 1.1 Cover acceptance and failure cases
- [x] 1.2 Implement family
- [x] 1.3 Run regression tests and exercise the packaged client

## Verification

Three isolated browser accounts verified invitation, acceptance, collection browsing, private progress, author-only editing, peer jump, outsider denial and revocation. An upgrade from schema 16 kept all 19 existing application tables unchanged on a temporary SQLite database. The SQL contracts for PostgreSQL and MariaDB require disposable instances and were not run in this pass.
