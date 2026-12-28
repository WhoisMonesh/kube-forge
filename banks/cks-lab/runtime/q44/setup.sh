#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course
cat <<'EOF' > /opt/course/kf-cosign-{{.tag}}.yaml
apiVersion: security.kube-forge.io/v1
kind: SignaturePolicy
metadata:
  name: prod-image-signatures
spec:
  verifier: unsigned
  verifySignature: false
  publicKeyRef: /etc/keys/cosign.pub
EOF
