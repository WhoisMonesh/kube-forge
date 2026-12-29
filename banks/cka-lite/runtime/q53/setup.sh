#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: {{.ds}}
  namespace: {{.namespace}}
spec:
  selector:
    matchLabels:
      app: {{.ds}}
  template:
    metadata:
      labels:
        app: {{.ds}}
    spec:
      containers:
        - name: agent
          image: busybox:does-not-exist-999
          command: ["sh", "-c", "sleep 3600"]
EOF
