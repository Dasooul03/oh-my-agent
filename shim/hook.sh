#!/bin/bash
# oma hook shim — bash
# Installed by: oma audit install / oma policy install
# Calls: oma hook ingest <agent> <event>
set -euo pipefail
OMA="$(which oma 2>/dev/null || echo "")"
if [ -z "$OMA" ]; then
  exit 0
fi
exec "$OMA" hook ingest "$@"
