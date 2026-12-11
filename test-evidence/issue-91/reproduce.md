# Reproduce issue #91 locally

The [historical T6 runner](helpers/historical/run.sh) and the [per-task reports](README.md) record the actual commands and results. The [Linux launcher](helpers/reproduce.sh) is a documentation-era reconstruction. It keeps the successful T6 probes, chooses a new Compose project, checks for occupied ports, and generates its own private working directory. It does not need the original workstation’s temporary files or a retained T1 stack. The [PR #119 launcher run](launcher-review-run.md) is separate from the historical T6 checks and the [reviewer’s independent run](https://github.com/metroisjustabus/ProjectMetroASD/pull/119#pullrequestreview-6299993018).

## Live procedure

Run from the repository root on Linux with `ss` (iproute2), Git, Docker with the Compose plugin and access to a local daemon, curl, OpenSSL, Python 3, Node with WebSocket support, and a headless Chromium executable. Record the revision being verified. The Compose ports 5000, 5001, 5672, 8080, 8082, 8443, and 15672 and the Chromium debugging port 19237 must be free. Use a separate machine if these ports are occupied by shared services.

The launcher verifies Core health and waits for `https://localhost:8443/` to return the MetroIsJustABus HTML with the React root before opening Chromium. It creates a unique Compose project with fresh volumes and removes only that project's containers, network and volumes on exit. The generated env file, browser profile and credentials remain in its private local directory. Share sanitized evidence only.

```bash
CHROMIUM_BIN=/path/to/chrome-headless-shell bash test-evidence/issue-91/helpers/reproduce.sh
```

The launcher runs the healthy HTTPS baseline, the Notification outage with RabbitMQ running, the separate Ticketing outage and UI retry, the purchase and validation sequences, and both notification replay variants plus the distinct-occurrence control. It reuses the two T4 test accounts for T5 to stay within the signup rate limit. Review the [original and repeated outcomes](README.md) before comparing a new run.

The [T6 report](T6-handoff.md) records the WebApp, Go and RabbitMQ checks separately. The live procedure does not stop RabbitMQ or induce an acknowledgement-loss redelivery.
