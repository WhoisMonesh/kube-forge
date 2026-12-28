#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/kf-{{.tag}}.txt
# STALE-API-INVENTORY
EOF
