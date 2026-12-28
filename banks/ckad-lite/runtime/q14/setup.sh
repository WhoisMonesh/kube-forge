#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/ckad-q14-{{.pod}}.yaml
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/name: {{.pod}}
spec:
  securityContext:
    runAsNonRoot: false
    runAsUser: 0
  containers:
    - name: app
      image: busybox:1.37
      command: ["sleep", "3600"]
      resources:
        requests: { cpu: "20m", memory: "32Mi" }
EOF
kubectl apply -f /opt/course/ckad-q14-{{.pod}}.yaml
