#!/usr/bin/env bash
set -euo pipefail
kubectl apply -f - <<'EOF'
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
