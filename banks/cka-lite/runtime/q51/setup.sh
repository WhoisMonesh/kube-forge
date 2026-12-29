#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: v1
kind: Service
metadata:
  name: {{.svc}}
  namespace: {{.namespace}}
  labels:
    app: stateful-web
spec:
  type: ClusterIP
  sessionAffinity: None
  selector:
    app: stateful-web
  ports:
    - name: http
      port: 80
      targetPort: 80
EOF
