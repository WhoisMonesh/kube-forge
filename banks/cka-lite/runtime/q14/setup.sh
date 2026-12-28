#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
rm -f {{.outFile}}
cat <<'EOF' > {{.outFile}}
# STALE-REPORT: regenerate from live cluster state
EOF
