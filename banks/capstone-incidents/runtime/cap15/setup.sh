#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap15
cat <<'KF_EOF_CAP15' > /opt/course/capstone/cap15/values-prod.yaml
replicaCount: 1
env: {{.env}}
ingress:
  enabled: true
  tls:
    enabled: false
resources:
  limits:
    memory: 64Mi
KF_EOF_CAP15
cat <<'KF_EOF_CAP15' > /opt/course/capstone/cap15/kustomization.yaml
apiVersion: kustomize.config.k8s.io/v1beta1
kind: Kustomization
namespace: staging
resources:
  - ../../base
KF_EOF_CAP15
