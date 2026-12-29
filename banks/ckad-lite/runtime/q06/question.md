# Incomplete Batch Reconciliation Job

A scheduled reconciliation batch Job **`{{.job}}`** in namespace **`{{.namespace}}`** (manifest: **the live cluster resource**) ran only a single completion instead of the required **`{{.completions}}`** executions.

## Acceptance Criteria
- Update Job **`{{.job}}`** so **`spec.completions`** is set to **`{{.completions}}`**.
- Keep `restartPolicy: Never`, container image, command, and resource limits intact.
