### Incident Ticket: RUN-404 — Worker Pod Stuck in CrashLoopBackOff

`Pod/{{.pod}}` in namespace `{{.namespace}}` cannot stay running after a recent config migration. Investigate both its container entrypoint and its environment Secret reference.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Valid Secret in namespace:** `db-creds` (key `TOKEN`)

**Acceptance criteria:**
- `Pod/{{.pod}}` launches cleanly using `/bin/sh` with no broken command binary remaining.
- Environment variable `DB_TOKEN` references existing Secret `db-creds`.
- `Pod/{{.pod}}` reaches `Running` phase.
