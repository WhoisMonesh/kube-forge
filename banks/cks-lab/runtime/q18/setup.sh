#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cks-q18-sec-route.yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: {{.route}}
  namespace: {{.namespace}}
spec:
  parentRefs:
    - name: debug-gw
  rules:
    - matches:
        - path:
            type: PathPrefix
            value: /admin
      backendRefs:
        - name: internal-svc
          port: 80
EOF
kubectl apply -f /opt/course/cks-q18-sec-route.yaml || true
