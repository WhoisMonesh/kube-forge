#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q13-toleration.yaml
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
  labels:
    app: {{.pod}}
    tier: dedicated-worker
spec:
  tolerations:
    - key: wrong-key
      operator: Equal
      value: wrong-val
      effect: PreferNoSchedule
  containers:
    - name: worker
      image: busybox:1.37
      command: ["sh", "-c", "sleep 3600"]
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
        limits:
          memory: 32Mi
EOF
kubectl apply -f /opt/course/cka-q13-toleration.yaml
