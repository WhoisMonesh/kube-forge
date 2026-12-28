#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create ns {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/ckad-q09-{{.pod}}.yaml
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
  labels:
    app.kubernetes.io/name: {{.pod}}
spec:
  initContainers:
    - name: log-shipper
      image: busybox:1.37
      restartPolicy: Never
      command: ["sh", "-c", "tail -F /var/log/app/events.log 2>/dev/null || sleep 3600"]
      volumeMounts:
        - name: logs
          mountPath: /var/log/app
  containers:
    - name: app
      image: busybox:1.37
      command: ["sh", "-c", "echo started >> /var/log/app/events.log && sleep 3600"]
      volumeMounts:
        - name: logs
          mountPath: /var/log/app
  volumes:
    - name: logs
      emptyDir: {}
EOF
kubectl apply -f /opt/course/ckad-q09-{{.pod}}.yaml
