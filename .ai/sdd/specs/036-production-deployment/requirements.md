# Requirements - Production deployment

| ID | Requirement | Source |
|---|---|---|
| PD-01 | The strategy is blue/green and is documented, with the alternatives considered | #36 |
| PD-02 | Production has its own GitHub environment, secrets, Compose project, network and volumes. No value or volume is shared with dev | #36, AGENTS §6 |
| PD-03 | A release uses the images CI published for one commit, identified by SHA. `latest` is never deployed | #36, NFR5 |
| PD-04 | Visitors are moved only after the new colour is healthy and passes the smoke test. If it fails, the current colour keeps serving | NFR1, NFR7 |
| PD-05 | Rollback to the previous colour is one command or one workflow run, without a build. An older published SHA can be released again | #36 |
| PD-06 | Each SQLite database is backed up before the new colour starts | MI-07 |
| PD-07 | A migration must work with the previous version too: add first, remove in a later release | AGENTS §5.8 |
| PD-08 | While both colours run, purchases, validations and notifications keep a single effect | NFR3 |
| PD-09 | Only the public HTTPS address is reachable from outside | NFR6, spec 031 |
| PD-10 | Production starts with the seed network and no demo data | Dados_Seed |
