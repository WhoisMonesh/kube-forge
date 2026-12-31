#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/ckad-q18-app.yaml
apiVersion: v1
kind: PersistentVolumeClaim
metadata:
  name: {{.deploy}}-data
  namespace: {{.namespace}}
spec:
  accessModes: ["ReadWriteOncePod"]
  resources:
    requests:
      storage: 64Mi
---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.deploy}}
  namespace: {{.namespace}}
spec:
  replicas: 1
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxSurge: 1
      maxUnavailable: 0
  selector:
    matchLabels:
      app: {{.deploy}}
  template:
    metadata:
      labels:
        app: {{.deploy}}
    spec:
      terminationGracePeriodSeconds: 2
      containers:
        - name: ledger
          image: busybox:1.37
          command: ["sh", "-c", "echo started $APP_VERSION >> /data/ledger.log; sleep 3600"]
          env:
            - name: APP_VERSION
              value: v1
          resources:
            requests:
              cpu: 10m
              memory: 16Mi
            limits:
              memory: 64Mi
          volumeMounts:
            - name: data
              mountPath: /data
      volumes:
        - name: data
          persistentVolumeClaim:
            claimName: {{.deploy}}-data
EOF
kubectl apply -f /opt/course/ckad-q18-app.yaml
kubectl rollout status deployment/{{.deploy}} -n {{.namespace}} --timeout=90s
sed -i.bak 's/value: v1/value: v2/' /opt/course/ckad-q18-app.yaml && rm -f /opt/course/ckad-q18-app.yaml.bak
kubectl apply -f /opt/course/ckad-q18-app.yaml
