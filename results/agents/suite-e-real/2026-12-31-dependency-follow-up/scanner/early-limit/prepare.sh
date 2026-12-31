#!/usr/bin/env bash
# Apply the diagnostic heap setting to a private copy of the wrapper.
set -euo pipefail
sed 's/^unset GOMEMLIMIT$/export GOMEMLIMIT=8192MiB GODEBUG=gctrace=1/' "$ROOT/scripts/capped-scan.sh" >"$WORK/capped-heap.sh"
chmod +x "$WORK/capped-heap.sh"
