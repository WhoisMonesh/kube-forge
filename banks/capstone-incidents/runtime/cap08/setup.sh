#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap08
cat <<'KF_EOF_CAP08' > /opt/course/capstone/cap08/pdb.yaml
apiVersion: policy/v1
kind: PodDisruptionBudget
metadata:
  name: {{.app}}-pdb
  namespace: {{.namespace}}
spec:
  minAvailable: 100%
  selector:
    matchLabels:
      app: {{.app}}
KF_EOF_CAP08
cat <<'KF_EOF_CAP08' > /opt/course/capstone/cap08/priorityclass.yaml
apiVersion: scheduling.k8s.io/v1
kind: PriorityClass
metadata:
  name: {{.app}}-critical
value: 10
globalDefault: true
description: Critical ingress priority class
KF_EOF_CAP08
