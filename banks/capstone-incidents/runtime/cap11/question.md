# Compliance Audit Finding: SEV-1 Container Escape Exposure (hostPID, hostNetwork & Capabilities)

Runtime admission review rejected `{{.app}}` in `{{.namespace}}` for exposing host namespaces and writable root filesystem.

## Staged Incident Files
- `/opt/course/capstone/cap11/pod.yaml`

- `/opt/course/capstone/cap11/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap11/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- Disable `hostPID` and `hostNetwork`.
- Set `readOnlyRootFilesystem: true` and `allowPrivilegeEscalation: false`.
