# SEV-1 Alert: SEV-1 Cross-Namespace NetworkPolicy Blackhole

Frontend pods in `{{.frontend_ns}}` cannot reach backend pods in `{{.backend_ns}}` on TCP port `{{.port}}` after a policy rollout.

## Staged Incident Files
- `/opt/course/capstone/cap04/allow-frontend.yaml`
- `/opt/course/capstone/cap04/egress-dns.yaml`

- `/opt/course/capstone/cap04/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap04/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- `allow-frontend.yaml`: target `tier: backend`, allow traffic from namespace `{{.frontend_ns}}`, and open TCP port `{{.port}}`.
- `egress-dns.yaml`: allow UDP DNS egress on port `53`.
