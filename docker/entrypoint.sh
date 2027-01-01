#!/bin/sh
# Mira container entrypoint.
#
# Starts as root only long enough to make the SSD-backed /data volume writable
# for the unprivileged "mira" user, then drops privileges permanently.
# The photo library (/photos) is never touched here, so container start never
# wakes a sleeping mechanical disk.
set -eu

DATA_DIR="${DATA_DIR:-/data}"

mkdir -p "$DATA_DIR/cache/thumb" "$DATA_DIR/cache/preview"
chown mira:mira "$DATA_DIR" "$DATA_DIR/cache" "$DATA_DIR/cache/thumb" "$DATA_DIR/cache/preview" 2>/dev/null || true
# Repair ownership of cache files left by an earlier run with a different uid.
# This only walks the SSD cache directory, never the photo library.
chown -R mira:mira "$DATA_DIR/cache" 2>/dev/null || true
if [ -f "$DATA_DIR/index.json" ]; then
  chown mira:mira "$DATA_DIR/index.json" 2>/dev/null || true
fi

exec su-exec mira:mira /usr/local/bin/mira
