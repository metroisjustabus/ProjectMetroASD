#!/bin/sh
# Core entrypoint: make /data writable by `app` (new and existing volumes),
# then exec the Core binary as `app`. Runs as root only for the chown step.
#
# Why: Docker does not re-chown an existing named volume on start, and a fresh
# volume is only seeded with image ownership when the image has the directory.
# Repairing here covers both cases (review: DB writable with new *and* existing
# volume). The serving process is still non-root.
set -eu

mkdir -p /data

# Repair ownership only where needed (directory + any DB files present).
chown app:app /data
if [ -e /data/core.db ]; then
    chown app:app /data/core.db /data/core.db-journal /data/core.db-wal /data/core.db-shm 2>/dev/null || true
fi

exec su-exec app:app /app/core