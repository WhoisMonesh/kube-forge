#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q53-daemonset.yaml
apiVersion: apps/v1
kind: DaemonSet
metadata:
  name: {{.ds}}
  namespace: {{.namespace}}
  labels:
    app: {{.ds}}
spec:
  selector:
    matchLabels:
      app: {{.ds}}
  template:
    metadata:
      labels:
        app: {{.ds}}
    spec:
      containers:
        - name: agent
          image: busybox:1.37
          command: ["sh", "-c", "sleep 3600"]
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 32Mi
EOF
kubectl delete daemonset {{.ds}} -n {{.namespace}} --ignore-not-found=true
