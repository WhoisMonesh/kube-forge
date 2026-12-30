#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap14
cat <<'KF_EOF_CAP14' > /opt/course/capstone/cap14/deploy.yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.app}}
  namespace: {{.namespace}}
spec:
  replicas: 2
  template:
    spec:
      containers:
        - name: nginx
          image: nginx:1.27-alpine
          readinessProbe:
            httpGet:
              path: /bad-health
              port: 80
          volumeMounts:
            - name: cfg
              mountPath: /etc/nginx/conf.d/app.conf
              subPath: wrong.conf
      volumes:
        - name: cfg
          configMap:
            name: {{.app}}-cm
KF_EOF_CAP14
cat <<'KF_EOF_CAP14' > /opt/course/capstone/cap14/configmap.yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: {{.app}}-cm
  namespace: {{.namespace}}
data:
  app.conf: "server { listen 80; }"
KF_EOF_CAP14
