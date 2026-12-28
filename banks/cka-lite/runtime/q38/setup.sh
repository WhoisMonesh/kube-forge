#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q38-pdb.yaml
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: {{.pdb}}
  namespace: {{.namespace}}
  labels:
    app: web
spec:
  minAvailable: 0
  selector:
    matchLabels:
      app: web
EOF
kubectl apply -f /opt/course/cka-q38-pdb.yaml
