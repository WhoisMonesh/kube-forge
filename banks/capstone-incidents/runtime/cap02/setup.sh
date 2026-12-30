#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap02
cat <<'KF_EOF_CAP02' > /opt/course/capstone/cap02/gateway.yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: prod-gw
  namespace: {{.namespace}}
  labels:
    owner: {{.owner}}
spec:
  gatewayClassName: cilium
  listeners:
    - name: https
      protocol: HTTP
      port: 443
      tls:
        mode: Terminate
        certificateRefs:
          - name: expired-edge-cert
KF_EOF_CAP02
cat <<'KF_EOF_CAP02' > /opt/course/capstone/cap02/httproute.yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: {{.app}}-route
  namespace: {{.namespace}}
spec:
  parentRefs:
    - name: staging-gw
  rules:
    - backendRefs:
        - name: {{.app}}-svc
          port: 9999
KF_EOF_CAP02
cat <<'KF_EOF_CAP02' > /opt/course/capstone/cap02/service.yaml
apiVersion: v1
kind: Service
metadata:
  name: {{.app}}-svc
  namespace: {{.namespace}}
spec:
  selector:
    app: {{.app}}
  ports:
    - name: http
      port: {{.port}}
      targetPort: {{.port}}
KF_EOF_CAP02
