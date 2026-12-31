### Incident Ticket: CKAD-517 — Nightly Import Loads One Quarter of the Data

`Job/{{.job}}` in namespace `{{.namespace}}` splits a customer import into **4 partitions**, one per Pod. It reports `Complete`, yet only partition `0` ever reaches the database, and it is loaded four times.

- **Namespace:** `{{.namespace}}`
- **Job:** `{{.job}}` (manifest: `/opt/course/ckad-q17-job.yaml`)

The container already picks its partition from the variable Kubernetes gives to each Pod of a partitioned Job. The image and command are correct and must not change.

**Acceptance criteria:**
- `Job/{{.job}}` gives every Pod its own partition number, `0` to `3`.
- The Job has finished with all four partitions done exactly once.
- It still runs `4` completions, at most `2` at a time.
