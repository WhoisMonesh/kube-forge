### Reliability Ticket: STO-266 — Cap Ephemeral emptyDir Storage Usage

`Pod/{{.pod}}` in namespace `{{.namespace}}` configured a `10Gi` `emptyDir` scratch volume, risking node ephemeral-storage pressure on shared workers.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Required `sizeLimit`:** `64Mi`

**Acceptance criteria:**
- `Pod/{{.pod}}` caps `volumes[0].emptyDir.sizeLimit` at `64Mi`.
- Old `sizeLimit: 10Gi` is removed from the live cluster resource.
