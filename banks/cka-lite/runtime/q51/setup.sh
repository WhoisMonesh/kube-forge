#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q51-affinity.yaml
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
kubectl apply -f /opt/course/cka-q51-affinity.yaml
