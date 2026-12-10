# LOG-086 — Issue #91, verified T1 baseline

## 2026-12-10T21:33:26Z — T1 verified after merge

**Prompt**

~~~~text
[@idea.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/idea.md)[@prompt-log.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/prompt-log.md)[@design.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/design.md)[@tasks.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/tasks.md)[@requirements.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/requirements.md)[@plan.md](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/plan.md)[@.status](file:///home/jld/Documents/uc/MEI/1ano/ASD/ProjectMetroASD/.ai/sdd/specs/031-integrated-failure-recovery/.status)I’ve pulled the latest develop locally. Switch to test/failure-validation-recovery-idempotency and merge develop into it. Check git status first and preserve all staged, unstaged and untracked work, including the SDD files and T1 evidence. Use the actual test branch for verification.

Resolve any AI log conflicts by preserving both histories. LOG-075 already exists on develop, so renumber our colliding entries and update their references. Verify that develop is an ancestor of the test branch before resuming T1.

Then rebuild the isolated stack and finish T1 on the updated branch. Verify the healthy passenger Notifications page through the WebApp and record the actual results. Check off T1 only if all baseline checks pass. Stop before T2.

A merge commit is allowed if needed. Leave the T1 changes uncommitted and do not push.
~~~~

**Outcome:** Started from a clean test branch, preserved both AI histories and renumbered the existing T1 records to LOG-084 and LOG-085. Merge commit `a064267` contains local develop `72531f6`. The rebuilt isolated stack passed all T1 baseline checks, including the live passenger Notifications page in Chromium. Marked T1 complete and stopped before T2. Stopped the local stack with volumes retained. Left the T1 verification changes uncommitted and did not push.

**Evidence:** `convo_log_files/2026-12-10/LOG-086-issue-91-t1-verified.md`

## Commands and evidence

Revision `a064267`, branch `test/failure-validation-recovery-idempotency`, service date 2026-12-10 Europe/Lisbon. Origin `https://localhost:8443`. The initial `git status --short --branch` showed the test branch with a clean index and worktree. The earlier SDD and evidence files were already committed. `git merge --no-ff --no-commit develop` conflicted only in `docs/AI_LOGS.md`; the merge resolution preserved both histories. `git merge-base --is-ancestor develop HEAD` returned 0 before building.

```bash
ss -ltn | awk '$4 ~ /:(5000|5001|8082|8443|5672|15672)$/ {print; occupied=1} END {exit occupied}'
run=$(cat /tmp/metro-91-updated-active)
compose=(docker compose --env-file "$run/local.env" -p metro-91-t1-updated -f deploy/docker-compose.local.yml)
"${compose[@]}" up -d --build
"${compose[@]}" ps
for url in https://localhost:8443/health http://localhost:5001/health http://localhost:8082/health; do
  curl -kfSs --max-time 10 "$url"
done
curl -kfSs --max-time 10 https://localhost:8443/ -o "$run/index.html"
"${compose[@]}" exec -T rabbitmq rabbitmq-diagnostics -q ping
"${compose[@]}" exec -T rabbitmq rabbitmqctl list_queues name messages_ready messages_unacknowledged consumers
PYTHONDONTWRITEBYTECODE=1 python3 /tmp/metro-91-updated-check.py "$run/local.env" "$run/browser-fixture.json"
node /tmp/metro-91-updated-browser.mjs "$run/browser-fixture.json"
"${compose[@]}" stop
"${compose[@]}" ps -a --format '{{.Service}} {{.State}}'
```

The Python driver repeated the HTTPS and API checks described in LOG-085 on a new database and created a fresh subscription. Chromium used the real Core session, clicked Notifications, checked for an HTTP 200 JSON response and the passenger's empty state, then verified the Network timetable. Credentials, session tokens and the generated environment are excluded from evidence. Local run output: `/tmp/metro-91-updated.ThKcdy/{compose-up,checks,cleanup}.log`. The temporary Python and Chromium driver paths above are local to this run.

| Check | Actual observation |
|---|---|
| Compose/health | Five services started; Core, Ticketing and Notification returned ok; Notification reported broker connected. |
| Network and timetables | Four lines; 32 L1 stops; 66 dated L1 trips; 32 stops on the selected trip; 178 Coimbra-B timetable rows. Chromium rendered the timetable. |
| Roles and Ticketing | Staff and passenger authenticated; four ticket types; empty fresh-passenger wallet and Staff history; occupancy 0/80 with no observation. |
| Notification and RabbitMQ | Subscription created; passenger list empty at baseline. `notification.events` had 0 ready, 0 unacknowledged, 1 consumer; DLQ empty. Chromium rendered “You have no notifications yet.” from a real HTTP 200 API response. |
| Cleanup | All five containers exited after the isolated project was stopped; volumes retained. |

Fixtures: L1 ID `3af8344c-2177-5ba0-9f1f-e0f0086db37c`, dated trip `072732c0-ff5c-5dfb-92de-add1dd832aa6`, Coimbra-B `ca49fd23-b99b-5e27-80b3-fff6be8b0a30`, subscription `bb648f04-2e9d-4b9c-a3a2-be6e8659126c`. Existing coverage is inventoried in LOG-085. Neither outage nor replay scenarios were run during T1.
