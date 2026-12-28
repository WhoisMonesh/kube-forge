#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/kf-audh-{{.tag}}.yaml
apiVersion: audit.k8s.io/v1
kind: Policy
omitStages:
  - "RequestReceived"
rules:
  - level: RequestResponse
    nonResourceURLs:
      - /healthz*
      - /readyz*
  - level: Metadata
    resources:
      - group: ""
        resources: ["pods"]
EOF
