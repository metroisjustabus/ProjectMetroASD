# LOG-130 — README and demo videos

- **Date:** 2026-12-11
- **Member:** João Canais
- **AI tool:** Claude Code (Claude Opus 5.5)

## Requests (summary)

1. The member asked for two recordings of all features, one desktop and one mobile, with the passenger on one side and Staff on the other. The target was the deployed system, and all changes had to be reverted at the end.
2. Production (`debian`) was offline, so the member said to record on the development environment.
3. The member then asked for a README and for the videos to be pushed to `main`.

## What the agent did

- **Recording script.** Wrote a Playwright script that drives two browser contexts at the same time (passenger and Staff) with captions that cite requirement IDs.
  - It was rehearsed on the local stack first.
  - It was then run against the dev environment, once per viewport.
- **Staff account on dev.** The agent's attempt to change the `development` secrets was blocked by the permission system. The member ran a prepared script that created the demo Staff account (MI-05).
- **Reverts.** After each run, the agent checked through the API that:
  - the stop name and the route were restored;
  - every disrupted trip was back to "On time".
- **Video composition.** Joined the two sessions side by side with ffmpeg and sampled frames to check them.
- **First desktop run discarded.** Its route caption said "2 to 5 min" while the real value on dev was 5 to 8. The agent fixed the caption to use the real value and recorded the desktop video again.
- **Files.** Added the root `README.md` (none existed) and `docs/demo/` with the two MP4 files and their README.

## Errors / rework

- The production runner was offline, so the deploy stayed queued. The recordings had to be made on dev instead.
- The first mobile composition left grey space around the page. The fix crops the page area and scales it.
- The first desktop caption was wrong (see above) and that take was re-recorded.
