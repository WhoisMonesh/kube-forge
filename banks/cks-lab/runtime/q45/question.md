### Supply Chain Ticket: SUP-145 — Pin Pod Image Away from `:latest`

`Pod/{{.pod}}` in namespace `{{.namespace}}` uses the mutable tag `busybox:latest`. Pin it to `busybox:1.37`.

- **Namespace / Pod:** `{{.namespace}}` / `{{.pod}}`
- **Target image:** `busybox:1.37`
- **Staged manifest:** `/opt/course/cks-q45-tag.yaml`

**Acceptance criteria:**
- `Pod/{{.pod}}` runs `busybox:1.37` and `:latest` is removed from `/opt/course/cks-q45-tag.yaml`.
