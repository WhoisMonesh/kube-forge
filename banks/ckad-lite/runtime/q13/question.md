# Service Discovery Label Drift

In namespace **`{{.namespace}}`**, Pod **`{{.pod}}`** (manifest: **`/opt/course/ckad-q13-{{.pod}}.yaml`**) is missing its proper tier classification label and is currently tagged as `tier=unclassified`, breaking Service and dashboard selectors.

## Acceptance Criteria
- Update Pod **`{{.pod}}`** so label **`tier`** is set to **`{{.tier}}`**.
- Keep all existing Pod labels, annotations, and container configuration intact.
