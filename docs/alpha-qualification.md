# Alpha qualification

No release gate is considered passed without recorded evidence for the exact
candidate commit. Record commands, platform, results and relevant logs.

| Gate | Required evidence | Initial status |
| --- | --- | --- |
| Go CI | Formatting, vet, race tests, vulnerability scan | Pending |
| Fresh data | Private empty directory initializes schema 8 | Test added; pending |
| Import | Original and derivative, duplicate and invalid input | Pending |
| Rights | Missing, corrupt, expired and revoked evidence/approval block export | Pending |
| Listing | Valid current revisions export; stale or invalid profiles block | Pending |
| Export | ZIP contents and hashes match, private evidence excluded | Pending |
| Security | Host, origin, password, write marker and body limits | Pending |
| Browser | Manual complete workflow with synthetic assets | Pending |
| Container | AMD64 and ARM64 builds; non-root and loopback checks | Pending |
| Recovery | Offline backup and isolated restore drill | Pending |
| Resources | Measured memory and CPU during import/export on target host | Pending |

Use synthetic fixtures only. Do not publish private documents or passwords.
A failed or untested gate blocks qualification; record any explicitly accepted
scope reduction separately. A green CI does not substitute for browser,
container or recovery checks.
