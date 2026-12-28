#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/kf-inv-{{.tag}}.txt
# STALE-NS-INVENTORY
EOF
