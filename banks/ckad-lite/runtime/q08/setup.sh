#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/ckad-q08-{{.pod}}.yaml
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/name: {{.pod}}
spec:
  initContainers:
    - name: legacy-init
      image: busybox:1.37
      command: ["sh", "-c", "echo ready > /work/boot.ok"]
      volumeMounts:
        - name: work
          mountPath: /work
  containers:
    - name: app
      image: busybox:1.37
      command: ["sh", "-c", "cat /work/boot.ok && sleep 3600"]
      volumeMounts:
        - name: work
          mountPath: /work
  volumes:
    - name: work
      emptyDir: {}
EOF
kubectl apply -f /opt/course/ckad-q08-{{.pod}}.yaml
