# CronJob Schedule Drift Ticket

Operations reported that CronJob **`{{.cron}}`** in namespace **`{{.namespace}}`** (manifest: **the live cluster resource**) is running on an outdated yearly schedule instead of the agreed window.

## Acceptance Criteria
- Update CronJob **`{{.cron}}`** in namespace **`{{.namespace}}`** to schedule **`{{.schedule}}`**.
- Keep the existing `jobTemplate`, `concurrencyPolicy`, and container settings intact.
