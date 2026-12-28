#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q44-headless.yaml
apiVersion: v1
kind: Service
metadata:
  name: {{.svc}}
  namespace: {{.namespace}}
  labels:
    app: db
spec:
  type: ClusterIP
  selector:
    app: db
  ports:
    - name: postgres
      port: 5432
      targetPort: 5432
EOF
kubectl apply -f /opt/course/cka-q44-headless.yaml
