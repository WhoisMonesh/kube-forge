#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f -
cat <<'EOF' > /opt/course/cka-q27-cronjob.yaml
apiVersion: batch/v1
kind: CronJob
metadata:
  name: {{.cj}}
  namespace: {{.namespace}}
  labels:
    app: {{.cj}}
spec:
  schedule: "*/15 * * * *"
  suspend: true
  concurrencyPolicy: Forbid
  jobTemplate:
    spec:
      template:
        metadata:
          labels:
            app: {{.cj}}
        spec:
          restartPolicy: OnFailure
          containers:
            - name: reporter
              image: busybox:1.37
              command: ["sh", "-c", "date; echo ok"]
              resources:
                requests:
                  cpu: 10m
                  memory: 16Mi
                limits:
                  memory: 32Mi
EOF
kubectl apply -f /opt/course/cka-q27-cronjob.yaml
