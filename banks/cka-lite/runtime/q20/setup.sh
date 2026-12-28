#!/usr/bin/env bash
set -euo pipefail
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' | kubectl apply -f -
apiVersion: v1
kind: Service
metadata: { name: {{.svc}}, namespace: {{.namespace}} }
spec:
  selector: { app: web }
  ports: [{ port: 80, targetPort: 9999 }]
EOF
