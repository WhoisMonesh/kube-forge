#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap01
cat <<'KF_EOF_CAP01' > /opt/course/capstone/cap01/deployment.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.app}}
  namespace: {{.namespace}}
  labels:
    app: {{.app}}
    ticket: {{.ticket}}
spec:
  replicas: 2
  selector:
    matchLabels:
      app: {{.app}}
  template:
    metadata:
      labels:
        app: {{.app}}
    spec:
      containers:
        - name: web
          image: nginx:1.27-alpine
          command: ["/bin/broken_entry"]
          ports:
            - containerPort: {{.port}}
          securityContext:
            privileged: true
            runAsNonRoot: false
            allowPrivilegeEscalation: true
KF_EOF_CAP01
cat <<'KF_EOF_CAP01' > /opt/course/capstone/cap01/service.yaml
apiVersion: v1
kind: Service
metadata:
  name: {{.app}}-svc
  namespace: {{.namespace}}
spec:
  type: ClusterIP
  selector:
    app: wrong-selector
  ports:
    - name: http
      port: 80
      targetPort: {{.port}}
KF_EOF_CAP01
cat <<'KF_EOF_CAP01' > /opt/course/capstone/cap01/namespace.yaml
apiVersion: v1
kind: Namespace
metadata:
  name: {{.namespace}}
  labels:
    pod-security.kubernetes.io/enforce: privileged
    env: prod
KF_EOF_CAP01
