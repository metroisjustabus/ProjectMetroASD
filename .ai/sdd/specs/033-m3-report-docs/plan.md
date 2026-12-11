# Plan - Report: Architecture, Traceability & CI/CD

## Objective
Document the technical aspects of the project in the report folder to satisfy the final delivery requirements.

## Proposed Decisions
| ID | Question | Recommendation |
|---|---|---|
| D1 | Where to put the docs? | Create `docs/report/architecture-and-processes.md`. |
| D2 | Traceability format | A Markdown table linking FR/NFR -> Issue -> PR. |
| D3 | CI/CD explanation | Document the jobs in `.github/workflows/ci-docker.yml` and `cd.yml`, including the gates. |

## Validation Plan
- Verify that all requirements in `docs/requirements.md` are mapped.
- Verify that the CI/CD explanation matches the actual YAML files.
- Link the new document in `docs/deliveries.md`.
