#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/kf-trivy-{{.tag}}.txt
# STALE-TRIVY-REPORT
EOF
