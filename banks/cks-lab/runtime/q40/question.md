### Critical Finding: SEC-140 — Container Running in Privileged Mode

`Pod/{{.pod}}` in namespace `{{.namespace}}` runs with `privileged: true`, granting near-root access to the underlying host node.

- **Namespace / Pod:** `{{.namespace}}` / `{{.pod}}`
- **Staged manifest:** `/opt/course/cks-q40-priv.yaml`

**Acceptance criteria:**
- Set `privileged: false` on container `app` and recreate `Pod/{{.pod}}`.
