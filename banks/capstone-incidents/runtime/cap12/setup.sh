#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap12
cat <<'KF_EOF_CAP12' > /opt/course/capstone/cap12/deploy.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.app}}
  namespace: {{.namespace}}
spec:
  replicas: 2
  template:
    spec:
      securityContext:
        seccompProfile:
          type: Unconfined
      containers:
        - name: app
          image: ghcr.io/acme/{{.app}}:latest
KF_EOF_CAP12
cat <<'KF_EOF_CAP12' > /opt/course/capstone/cap12/verify-policy.json
{
  "verifySignatures": false,
  "blockCriticalCVEs": false
}
KF_EOF_CAP12
