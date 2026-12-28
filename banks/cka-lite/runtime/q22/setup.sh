#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' | kubectl apply -f -
apiVersion: apps/v1
kind: Deployment
metadata: { name: {{.dep}}, namespace: {{.namespace}} }
spec:
  replicas: 1
  selector: { matchLabels: { app: {{.dep}} } }
  template:
    metadata: { labels: { app: {{.dep}} } }
    spec:
      containers:
        - name: app
          image: busybox:1.37
          command: ["sleep", "3600"]
          resources: { limits: { memory: "16Mi" } }
EOF
