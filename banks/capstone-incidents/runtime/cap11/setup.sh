#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap11
cat <<'KF_EOF_CAP11' > /opt/course/capstone/cap11/pod.yaml
apiVersion: v1
kind: Pod
metadata:
  name: {{.app}}
  namespace: {{.namespace}}
spec:
  hostPID: true
  hostNetwork: true
  containers:
    - name: worker
      image: busybox:1.37
      command: ["sleep", "3600"]
      securityContext:
        readOnlyRootFilesystem: false
        allowPrivilegeEscalation: true
KF_EOF_CAP11
