# SEV-1 Alert: SEV-1 CoreDNS Loop, ndots Drift & Upstream Outage

Pods across all namespaces time out resolving internal services and external APIs (`ticket={{.ticket}}`). Inspect the CoreDNS ConfigMap and deployment probe configuration.

## Staged Incident Files
- `/opt/course/capstone/cap03/Corefile`
- `/opt/course/capstone/cap03/coredns-deploy.yaml`

- `/opt/course/capstone/cap03/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap03/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- `Corefile`: replace loopback forwarder `127.0.0.1` with upstream `{{.upstream}}`.
- `coredns-deploy.yaml`: scale `replicas` back to `2` and fix livenessProbe port to `8080`.
