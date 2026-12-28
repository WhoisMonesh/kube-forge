#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/kf-harden-{{.tag}}.md
# Worker Node SSH & Host Hardening Baseline

- Protocol 2
- PermitRootLogin yes
- PasswordAuthentication no
- MaxAuthTries 3
- ClientAliveInterval 300
- PermitEmptyPasswords no
EOF
