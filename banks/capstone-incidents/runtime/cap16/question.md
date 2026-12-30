# SEV-2 Alert: SEV-1 CronJob Backup Concurrency Pileup & History Exhaustion

Backup CronJob in `{{.namespace}}` flooded the node with overlapping jobs every minute and filled etcd with failed Job objects.

## Staged Incident Files
- `/opt/course/capstone/cap16/cronjob.yaml`

- `/opt/course/capstone/cap16/INCIDENT_RUNBOOK.md` *(incident timeline & triage runbook)*
- `/opt/course/capstone/cap16/diagnostics.log` *(live failure logs & audit events)*

## Acceptance Criteria
- Update `schedule` to `{{.schedule}}`.
- Set `concurrencyPolicy: Forbid`, `failedJobsHistoryLimit: 3`, and `successfulJobsHistoryLimit: 3`.
