# Post-Deploy Regression: SEV-1 Gateway API HTTPRoute, Backend Port & TLS Outage

External TLS traffic to `{{.app}}` in `{{.namespace}}` returns HTTP 404 and TLS handshake errors. Gateway, HTTPRoute, and Service manifests are out of sync.

## Staged Incident Files
- `/opt/course/capstone/cap02/gateway.yaml`
- `/opt/course/capstone/cap02/httproute.yaml`
- `/opt/course/capstone/cap02/service.yaml`

- `/opt/course/capstone/cap02/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap02/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- `gateway.yaml`: restore listener protocol `HTTPS` and reference `prod-edge-tls`.
- `httproute.yaml`: attach `parentRefs[0].name` to `prod-gw` and forward backendRef traffic to port `{{.port}}`.
