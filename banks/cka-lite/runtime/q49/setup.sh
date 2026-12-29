#!/usr/bin/env bash
set -euo pipefail
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
kubectl apply -f - <<'EOF'
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: {{.route}}
  namespace: {{.namespace}}
spec:
  parentRefs:
    - name: old-gw
  rules:
    - matches:
        - path:
            type: PathPrefix
            value: /deprecated
      backendRefs:
        - name: api-svc
          port: 80
EOF
