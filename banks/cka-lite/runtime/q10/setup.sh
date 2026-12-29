#!/usr/bin/env bash
set -euo pipefail
kubectl apply -f - <<'EOF'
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
