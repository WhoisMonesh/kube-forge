#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/kf-rbac-{{.tag}}.txt
# STALE-RBAC-AUDIT
EOF
