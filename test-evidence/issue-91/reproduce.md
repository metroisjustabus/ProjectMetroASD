# Reproduce issue #91 locally

The [historical T6 runner](helpers/historical/run.sh) and the [per-task reports](README.md) record the actual commands and results. The [portable launcher](helpers/reproduce.sh) is a documentation-era reconstruction. It keeps the successful T6 probes, chooses a new Compose project, checks for occupied ports, and generates its own private working directory. It does not need the original workstation’s temporary files or a retained T1 stack. This launcher was syntax-checked during consolidation and was not used to produce new scenario results.

## Live procedure

From the repository root, use the tested runtime revision `4ba71ef` or record the revision being verified. Use Docker Compose, OpenSSL, Python 3, Node with WebSocket support, headless Chromium, and free ports 5000, 5001, 5672, 8082, 8443, 15672, and 19237. If an unrelated stack occupies a port, stop that stack separately or run the checks on another host. The launcher stops only the Compose project it creates and retains its volumes. Its generated env file, browser profile and credentials are local fixtures and should stay out of shared evidence.

```bash
CHROMIUM_BIN=/path/to/chrome-headless-shell bash test-evidence/issue-91/helpers/reproduce.sh
```

The launcher runs the healthy HTTPS baseline, the Notification outage with RabbitMQ running, the separate Ticketing outage and UI retry, the purchase and validation sequences, and both notification replay variants plus the distinct-occurrence control. It reuses the two T4 test accounts for T5 to stay within the signup rate limit. Review the [original and repeated outcomes](README.md) before comparing a new run.

The [T6 report](T6-handoff.md) records the WebApp, Go and RabbitMQ checks separately. The live procedure does not stop RabbitMQ or induce an acknowledgement-loss redelivery.
