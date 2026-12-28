### Change Ticket: APP-258 — Standardize InitContainer Name for Monitoring

`Pod/{{.pod}}` in namespace `{{.namespace}}` uses an initContainer that populates a shared volume, but our pod log alerts expect the initContainer to be named `prepare`.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Required initContainer name:** `prepare`
- **Staged manifest:** `/opt/course/cka-q58-init.yaml`

**Acceptance criteria:**
- `Pod/{{.pod}}` has `initContainers[0].name: prepare` and reaches `Running` phase.
- Old name `broken-init` is removed from `/opt/course/cka-q58-init.yaml`.
