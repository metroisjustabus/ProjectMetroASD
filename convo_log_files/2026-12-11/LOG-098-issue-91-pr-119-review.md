## 2026-12-11T14:16:31Z — PR #119 review fixes (LOG-098)

### Exact prompt

```text
Address all feedback on PR #119 for issue #91. Work on test/failure-validation-recovery-idempotency. Read the latest review, AGENTS.md and the current branch diff before editing. Complete the following as one review-fix task.

1. Integrate current develop and resolve the numbering collisions.
   - Fetch origin/develop and the current heads of PRs #117, #118 and #120. Preserve existing local work. Merge origin/develop into the PR branch; a merge commit is allowed if needed.
   - Check the reviewer’s proposed spec 034 and LOG-086 through LOG-094 against develop and those PRs. Some numbers overlap our old range, so build an explicit old-to-new mapping before renaming anything.
   - If the proposed identifiers are available, use them. If any are taken, use the next verified free identifiers and explain the difference. Rename only issue #91’s records.
   - Resolve docs/AI_LOGS.md by preserving both sides’ summary rows and detailed entries. Update the spec directory, conversation-log filenames, anchors, evidence references and scripts. Preserve exact historical prompts and raw observations. Check for duplicate IDs and broken links.

2. Fix test-evidence/issue-91/helpers/reproduce.sh and reproduce.md.
   - Add port 8080 to the preflight checks alongside the other ports published by the current local Compose file.
   - Keep the Core health check and add a bounded readiness check for https://localhost:8443/. Verify that it serves the WebApp HTML. Report a clear error if the UI never becomes ready.
   - Document Linux as a prerequisite because the launcher uses ss. Keep the commands in reproduce.md consistent with the script.

3. Execute the actual launcher end to end.
   - Use a clean local Linux environment with the integrated develop code, an isolated Compose project and fresh test volumes. Run the exact command documented for another teammate. Leave shared dev/prod services alone.
   - Record the develop SHA, the exact code and script revision or working-tree diff tested, command, prerequisites, exit status, scenario results and cleanup. Save sanitized evidence under test-evidence/issue-91/ and link it from the index and reproduction guide.
   - Keep this run distinct from the original T1–T6 results and the reviewer’s independent run. A syntax check alone does not satisfy this request. If the launcher fails, fix the cause within scope and rerun. If execution is genuinely blocked, record the error and leave R6 verification pending.

4. Handle the two items that need human input.
   - Check whether the team already recorded agreement under AGENTS.md §3.6 to use the root test-evidence/ folder for #91 and #93. Link the decision if it exists. Otherwise draft a short decision for the team to confirm. Preserve the evidence in place pending that decision.
   - Inventory every issue #91 AI log missing autonomy or human minutes. Fill in values supported by existing records. For the rest, give me one table listing each LOG ID and the values I need to supply. Do not invent metrics or team approval.

5. Finish with git diff --check, shell syntax validation, link and ID checks, and the launcher result. Update the prompt and AI logs according to the repo rules. Report each review item as fixed, blocked or awaiting human input, with its evidence. Give me a suggested commit message and a short Portuguese reply I can paste into the PR.

Leave the review fixes uncommitted. Do not push, post comments or resolve GitHub review threads.
```

### Outcome

Integrated develop at `d4e7d1e` in merge `f495ed5` and preserved both AI log histories. Moved issue #91 to spec 034 and changed only its log identifiers using the recorded map. Updated the Linux launcher with port 8080 and bounded HTTPS WebApp readiness. The clean-runtime Compose run exited 0 after all scenarios, and the isolated runtime was removed. R6 verified. The team folder decision and per-log metrics remain pending. Review fixes are uncommitted.

[Launcher verification](../../test-evidence/issue-91/launcher-review-run.md) · [Review decisions](../../test-evidence/issue-91/review-119.md)
