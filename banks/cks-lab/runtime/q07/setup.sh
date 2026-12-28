#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/cks-falco
cat <<'EOF' > /opt/course/cks-falco/falco-alerts.log
2026-12-27T09:01:12.410Z WARNING Shell spawned inside container (user=root ns=payments pod=checkout-debug cmd=bash -i image=busybox:1.37)
2026-12-27T09:01:15.102Z NOTICE ServiceAccount token read (ns=payments pod=checkout-debug proc=cat file=/var/run/secrets/kubernetes.io/serviceaccount/token)
EOF
