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
cat <<'KF_RUNBOOK_CAP04' > /opt/course/capstone/cap04/INCIDENT_RUNBOOK.md
# Alert: CrossNamespaceAPITimeout (SEV-1) | PagerDuty #PD-9421

- **Scenario ID:** `cap04`
- **Workspace:** `/opt/course/capstone/cap04`
- **Bridge Channel:** `#inc-cap04-war-room`

## Incident Timeline
1) 05:00:12Z Zero-trust NetworkPolicy enforcement enabled.
2) 05:00:25Z Checkout frontend in {{.frontend_ns}} logged i/o timeout dialing {{.backend_ns}} port {{.port}}.
3) 05:00:49Z DNS lookups also failed (UDP/53 blocked by TCP/5353 egress rule).

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap04` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP04
cat <<'KF_LOGS_CAP04' > /opt/course/capstone/cap04/diagnostics.log
=== kube-forge live incident capture (cap04) ===
ERROR dial tcp 10.96.42.18:{{.port}}: i/o timeout (namespace={{.frontend_ns}} -> {{.backend_ns}})
ERROR lookup api-svc.{{.backend_ns}}.svc.cluster.local on 10.96.0.10:53: read udp: i/o timeout
Policy allow-frontend-to-api matched podSelector tier=wrong-tier (0 pods)
KF_LOGS_CAP04

# Seed live Kubernetes resources for terminal/k3s/noVNC inspection (non-fatal if admission rejects broken incident fields).
kubectl create namespace {{.backend_ns}} --dry-run=client -o yaml | kubectl apply -f - || true
kubectl create namespace {{.frontend_ns}} --dry-run=client -o yaml | kubectl apply -f - || true
kubectl apply -f /opt/course/capstone/cap04/allow-frontend.yaml || true
kubectl apply -f /opt/course/capstone/cap04/egress-dns.yaml || true
