#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap04
cat <<'KF_EOF_CAP04' > /opt/course/capstone/cap04/allow-frontend.yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-frontend-to-api
  namespace: {{.backend_ns}}
spec:
  podSelector:
    matchLabels:
      tier: wrong-tier
  policyTypes:
    - Ingress
  ingress:
    - from:
        - namespaceSelector:
            matchLabels:
              kubernetes.io/metadata.name: untrusted-ns
      ports:
        - protocol: TCP
          port: 1234
KF_EOF_CAP04
cat <<'KF_EOF_CAP04' > /opt/course/capstone/cap04/egress-dns.yaml
apiVersion: networking.k8s.io/v1
kind: NetworkPolicy
metadata:
  name: allow-dns-egress
  namespace: {{.frontend_ns}}
spec:
  podSelector: {}
  policyTypes:
    - Egress
  egress:
    - ports:
        - protocol: TCP
          port: 5353
KF_EOF_CAP04
