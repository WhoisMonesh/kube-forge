#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q50-route-hdr.yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: {{.route}}
  namespace: {{.namespace}}
spec:
  parentRefs:
    - name: staging-gw
  rules:
    - matches:
        - headers:
            - name: x-env
              value: canary
      backendRefs:
        - name: api-canary
          port: 80
EOF
kubectl apply -f /opt/course/cka-q50-route-hdr.yaml || true
