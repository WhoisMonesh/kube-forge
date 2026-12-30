# Compliance Audit Finding: SEV-1 Over-Privileged RBAC Escalation & ServiceAccount Token Leak

Security scanning flagged ServiceAccount `{{.sa}}` in `{{.namespace}}` with wildcard cluster privileges and automatic API token mounting enabled on non-API workloads.

## Staged Incident Files
- `/opt/course/capstone/cap09/role.yaml`
- `/opt/course/capstone/cap09/sa.yaml`
- `/opt/course/capstone/cap09/binding.yaml`

- `/opt/course/capstone/cap09/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap09/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- `role.yaml`: restrict `apiGroups` to `["apps"]`, `resources` to `["deployments"]`, and `verbs` to `["get", "list", "watch"]`.
- `sa.yaml`: set `automountServiceAccountToken: false`.
- `binding.yaml`: bind `subjects[0].name` to `{{.sa}}`.
