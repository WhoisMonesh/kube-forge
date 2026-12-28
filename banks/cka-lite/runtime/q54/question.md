### Change Ticket: BAT-254 — Increase Batch Job Completions and Parallelism

`Job/{{.job}}` in namespace `{{.namespace}}` is currently running serially with only `1` completion and `1` worker at a time. Configure it to finish `{{.completions}}` total runs with `2` workers in parallel.

- **Namespace:** `{{.namespace}}`
- **Job:** `{{.job}}`
- **Required:** `completions: {{.completions}}`, `parallelism: 2`
- **Staged manifest:** `/opt/course/cka-q54-job.yaml`

**Acceptance criteria:**
- `Job/{{.job}}` has `completions={{.completions}}` and `parallelism=2`.
- Staged manifest reflects both updated values.
