# Change Request: SEV-1 Scheduler Priority, Drain Deadlock & PDB Lockout

Rolling upgrades in `{{.namespace}}` hang during node drains while `{{.app}}` pods remain unschedulable due to an inverted `PriorityClass` and `minAvailable: 100%` PDB.

## Staged Incident Files
- `/opt/course/capstone/cap08/pdb.yaml`
- `/opt/course/capstone/cap08/priorityclass.yaml`

- `/opt/course/capstone/cap08/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap08/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- `pdb.yaml`: change `minAvailable` from `100%` to `1` so drains can evict pods one at a time.
- `priorityclass.yaml`: raise `value` to `100000` and set `globalDefault: false`.
