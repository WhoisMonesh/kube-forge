#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Pod
metadata: { name: {{.pod}}, namespace: {{.namespace}} }
spec:
  nodeSelector: { rack: nonexistent-99 }
  containers:
    - { name: app, image: "busybox:1.37", command: ["sleep", "3600"] }
EOF
