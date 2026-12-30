# Compliance Audit Finding: SEV-1 API Audit Policy & Falco Runtime Detection Blindspot

Blue-team exercises showed Secrets reads in `{{.rule_ns}}` produced zero audit events and Falco suppressed package-install alerts inside immutable containers.

## Staged Incident Files
- `/opt/course/capstone/cap10/audit-policy.yaml`
- `/opt/course/capstone/cap10/falco-local.yaml`

- `/opt/course/capstone/cap10/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap10/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- `audit-policy.yaml`: raise `secrets` audit level from `None` to `Metadata`.
- `falco-local.yaml`: monitor `apk, apt-get, yum` instead of `noop_bin` and set `priority: ERROR`.
