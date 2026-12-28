#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/cka-q10-priorityclass.yaml
apiVersion: scheduling.k8s.io/v1
kind: PriorityClass
metadata:
  name: {{.pc}}
  labels:
    scheduling.kube-forge.io/tier: critical
value: 500
globalDefault: false
preemptionPolicy: PreemptLowerPriority
description: "Priority class for mission-critical cluster workloads."
EOF
kubectl apply -f /opt/course/cka-q10-priorityclass.yaml
