#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/cka-q07-sc.yaml
apiVersion: storage.k8s.io/v1
kind: StorageClass
metadata:
  name: {{.sc}}
  labels:
    storage.kube-forge.io/tier: regional
provisioner: rancher.io/local-path
volumeBindingMode: Immediate
reclaimPolicy: Recycle
allowVolumeExpansion: true
EOF
kubectl apply -f /opt/course/cka-q07-sc.yaml || true
