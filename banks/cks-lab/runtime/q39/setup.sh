#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cks-q39-payment.yaml
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
  labels:
    app: {{.pod}}
    tier: pci-payment
spec:
  securityContext:
    runAsNonRoot: false
  containers:
    - name: payment
      image: busybox:1.37
      command: ["sh", "-c", "sleep 3600"]
      securityContext:
        readOnlyRootFilesystem: false
        allowPrivilegeEscalation: true
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
        limits:
          memory: 32Mi
EOF
kubectl apply -f /opt/course/cks-q39-payment.yaml
