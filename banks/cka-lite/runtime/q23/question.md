### Incident Ticket: SCH-229 — Pod Permanently Pending Due to Unmatched Node Label

`Pod/{{.pod}}` in namespace `{{.namespace}}` cannot be scheduled onto any node in the cluster (`FailedScheduling`).

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Staged manifest:** `/opt/course/cka-q23-nodesel.yaml`

**Acceptance criteria:**
- Replace the impossible `nodeSelector` constraint with standard Linux node selection (`kubernetes.io/os: linux`).
- Recreate `Pod/{{.pod}}` so it schedules cleanly into `Running` phase.
