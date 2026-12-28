#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q33-limitrange.yaml
apiVersion: v1
kind: LimitRange
metadata:
  name: default-limits
  namespace: {{.namespace}}
spec:
  limits:
    - type: Container
      default:
        memory: 2Gi
        cpu: 500m
      defaultRequest:
        memory: 64Mi
        cpu: 50m
EOF
kubectl apply -f /opt/course/cka-q33-limitrange.yaml
