#!/usr/bin/env bash
set -euo pipefail
mkdir -p /opt/course/capstone/cap02
cat <<'KF_EOF_CAP02' > /opt/course/capstone/cap02/gateway.yaml
apiVersion: gateway.networking.k8s.io/v1
kind: Gateway
metadata:
  name: prod-gw
  namespace: {{.namespace}}
  labels:
    owner: {{.owner}}
spec:
  gatewayClassName: cilium
  listeners:
    - name: https
      protocol: HTTP
      port: 443
      tls:
        mode: Terminate
        certificateRefs:
          - name: expired-edge-cert
KF_EOF_CAP02
cat <<'KF_EOF_CAP02' > /opt/course/capstone/cap02/httproute.yaml
apiVersion: gateway.networking.k8s.io/v1
kind: HTTPRoute
metadata:
  name: {{.app}}-route
  namespace: {{.namespace}}
spec:
  parentRefs:
    - name: staging-gw
  rules:
    - backendRefs:
        - name: {{.app}}-svc
          port: 9999
KF_EOF_CAP02
cat <<'KF_EOF_CAP02' > /opt/course/capstone/cap02/service.yaml
apiVersion: v1
kind: Service
metadata:
  name: {{.app}}-svc
  namespace: {{.namespace}}
spec:
  selector:
    app: {{.app}}
  ports:
    - name: http
      port: {{.port}}
      targetPort: {{.port}}
KF_EOF_CAP02
cat <<'KF_RUNBOOK_CAP02' > /opt/course/capstone/cap02/INCIDENT_RUNBOOK.md
# Alert: EdgeGatewayTLSFailure (SEV-1) | PagerDuty #PD-9412

- **Scenario ID:** `cap02`
- **Workspace:** `/opt/course/capstone/cap02`
- **Bridge Channel:** `#inc-cap02-war-room`

## Incident Timeline
1) 03:02:11Z Edge certificate renewal pipeline updated Gateway listener.
2) 03:02:19Z External curl requests to https://api.example.internal returned TLS alert / HTTP 404.
3) 03:02:44Z HTTPRoute status reported Accepted=False (NoMatchingParent: staging-gw not found).

## Triage Checklist
1. Inspect every staged configuration file in `/opt/course/capstone/cap02` and review `diagnostics.log`.
2. Apply minimal, surgical in-place edits (never truncate manifests to stubs).
3. Verify zero broken tokens remain and click **Check Task** (`Save & Re-check`).
4. Export your Post-Incident Review (`Export PIR (.md)`) after achieving `10/10`.
KF_RUNBOOK_CAP02
cat <<'KF_LOGS_CAP02' > /opt/course/capstone/cap02/diagnostics.log
=== kube-forge live incident capture (cap02) ===
Warning  TLSHandshake  1m44s  edge-envoy  protocol HTTP bound on listener port 443; client expected HTTPS
Warning  CertExpired   1m40s  cert-sync   secret/expired-edge-cert notAfter=2025-11-01T00:00:00Z
Warning  RouteDetach   1m12s  gateway-ctl HTTPRoute/{{.app}}-route parentRef staging-gw missing
Warning  BackendReset  48s    edge-envoy  upstream {{.app}}-svc:9999 connection refused (service exposes port {{.port}})
KF_LOGS_CAP02

# Seed live Kubernetes resources for terminal/k3s/noVNC inspection (non-fatal if admission rejects broken incident fields).
kubectl create namespace {{.namespace}} --dry-run=client -o yaml | kubectl apply -f - || true
kubectl apply -f /opt/course/capstone/cap02/gateway.yaml || true
kubectl apply -f /opt/course/capstone/cap02/httproute.yaml || true
kubectl apply -f /opt/course/capstone/cap02/service.yaml || true
