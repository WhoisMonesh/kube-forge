#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/ckad-q15-{{.svc}}.yaml
apiVersion: v1
kind: Service
metadata:
  name: {{.svc}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/component: database
spec:
  clusterIP: 10.43.100.10
  selector:
    app: db
  ports:
    - name: postgres
      port: 5432
      targetPort: 5432
EOF
kubectl apply -f /opt/course/ckad-q15-{{.svc}}.yaml
