#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/kf-imgpol-{{.tag}}.yaml
apiVersion: policy.kube-forge.io/v1
kind: AllowedRegistries
metadata:
  name: corp-image-policy
spec:
  enforce: true
  allowedPrefixes:
    - docker.io/untrusted-community
EOF
