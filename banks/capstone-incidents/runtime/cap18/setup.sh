#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap18
cat <<'KF_EOF_CAP18' > /opt/course/capstone/cap18/hpa.yaml
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: {{.app}}-hpa
  namespace: {{.namespace}}
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: old-search-v0
  minReplicas: 1
  maxReplicas: 1
  metrics:
    - type: Resource
      resource:
        name: cpu
        target:
          type: Utilization
          averageUtilization: 5
KF_EOF_CAP18
