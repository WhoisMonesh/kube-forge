#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q62-cm-vol.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{.cm}}
  namespace: {{.namespace}}
data:
  greeting: goodbye
---
apiVersion: v1
kind: Pod
metadata:
  name: {{.pod}}
  namespace: {{.namespace}}
spec:
  containers:
    - name: app
      image: busybox:1.37
      command: ["sh", "-c", "sleep 3600"]
      volumeMounts:
        - name: cfg
          mountPath: /etc/wrong-cfg
      resources:
        requests:
          cpu: 10m
          memory: 16Mi
        limits:
          memory: 32Mi
  volumes:
    - name: cfg
      configMap:
        name: {{.cm}}
EOF
kubectl apply -f /opt/course/cka-q62-cm-vol.yaml
