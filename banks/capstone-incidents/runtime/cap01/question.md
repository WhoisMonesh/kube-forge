# SEV-1 Alert: SEV-1 Checkout CrashLoop, Selector Drift & PSA Violation

Customer checkout requests return HTTP 503 after a midnight hotfix in namespace `{{.namespace}}`. Three simultaneous faults were introduced across the workload, Service, and namespace admission manifests.

## Staged Incident Files
- `/opt/course/capstone/cap01/deployment.yaml`
- `/opt/course/capstone/cap01/service.yaml`
- `/opt/course/capstone/cap01/namespace.yaml`

- `/opt/course/capstone/cap01/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap01/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- `deployment.yaml`: replace broken entrypoint `/bin/broken_entry` with `/docker-entrypoint.sh`, set `privileged: false`, `runAsNonRoot: true`, and `allowPrivilegeEscalation: false`.
- `service.yaml`: point `spec.selector.app` to `{{.app}}`.
- `namespace.yaml`: enforce Pod Security Admission level `restricted`.
