### Incident Ticket: BAT-255 — Overlapping Sync CronJob Runs Corrupting State

`CronJob/{{.cj}}` in namespace `{{.namespace}}` runs too frequently and permits overlapping executions, causing duplicate writes.

- **Namespace:** `{{.namespace}}`
- **CronJob:** `{{.cj}}`
- **Required schedule:** `*/15 * * * *`
- **Required `concurrencyPolicy`:** `Forbid`

**Acceptance criteria:**
- `CronJob/{{.cj}}` uses schedule `*/15 * * * *` and `concurrencyPolicy: Forbid`.
- Stale `Allow` policy is removed from the live cluster resource.
