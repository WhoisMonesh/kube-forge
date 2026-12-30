# On-Call Handoff: SEV-1 Observability Log Pipeline & Fluent Bit Config Drop

Centralized logs stopped arriving from cluster nodes in `{{.namespace}}`. Fluent Bit input parsing and output destination drifted.

## Staged Incident Files
- `/opt/course/capstone/cap20/fluent-bit.conf`
- `/opt/course/capstone/cap20/pipeline-meta.json`

- `/opt/course/capstone/cap20/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap20/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- `fluent-bit.conf`: use `Parser cri`, `Refresh_Interval 5`, `Host logs-ingest`, `Port 9200`, and `TLS On`.
- `pipeline-meta.json`: update `target` to `{{.endpoint}}` and `tlsEnabled` to `true`.
