# PR #119 review decisions

Checked the following fetched heads before renaming any records.

| Ref | SHA | Relevant claims |
|---|---|---|
| develop | `d4e7d1e` | Spec 033 and LOG-100. Its integration note reserves LOG-084–LOG-099 for PRs #117–#120. |
| PR #117 | `185c641` | LOG-084 |
| PR #118 | `7c59be0` | Spec 031 and LOG-085 |
| PR #120 | `98df2a5` | Spec 032 and LOG-084–LOG-088 |
| PR #119 before integration | `c73edec` | Issue #91 spec 031 and nine records, LOG-084–LOG-092 |

Spec 034 is free. PR #120 already uses three IDs in the proposed LOG-086–LOG-094 range. Retain the proposed free IDs and use the next free IDs for the three collisions. The review entry uses LOG-098.

| Previous ID | Current ID | Record |
|---|---|---|
| LOG-084 | LOG-095 | T1 approval blocker |
| LOG-085 | LOG-096 | T1 initial baseline |
| LOG-086 | LOG-097 | T1 verified after merge |
| LOG-087 | LOG-089 | T2 Notification recovery |
| LOG-088 | LOG-090 | T3 Ticketing recovery |
| LOG-089 | LOG-091 | T4 idempotency |
| LOG-090 | LOG-092 | T5 notification deduplication |
| LOG-091 | LOG-093 | T6 handoff |
| LOG-092 | LOG-094 | Evidence consolidation |

## Team decision pending

Proposed under AGENTS.md §3.6: keep the existing repository-root `test-evidence/` folder for sanitized verification evidence for issues #91 and #93. Use issue-specific subdirectories and link them from their SDD records and the issue #34 handoff. Preserve the existing files while the team confirms.

The PR #119 reviewer supported keeping the folder and asked for team confirmation. PR #120's review also asks for agreement. No team decision was found in the repository, those PRs or issue #34. [PR #119 review](https://github.com/metroisjustabus/ProjectMetroASD/pull/119#pullrequestreview-6299993018) · [PR #120](https://github.com/metroisjustabus/ProjectMetroASD/pull/120)

The issue #91 PR and its task records leave both metrics blank. The 30 minutes in PR #120 describe issue #93 in aggregate and do not provide per-log metrics for issue #91.
