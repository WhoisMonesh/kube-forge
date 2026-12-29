### Change Ticket: APP-258 — Standardize InitContainer Name for Monitoring

`Pod/{{.pod}}` in namespace `{{.namespace}}` uses an initContainer that populates a shared volume, but our pod log alerts expect the initContainer to be named `prepare`.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Required initContainer name:** `prepare`

**Acceptance criteria:**
- `Pod/{{.pod}}` has `initContainers[0].name: prepare` and reaches `Running` phase.
- Old name `broken-init` is removed from the live cluster resource.
