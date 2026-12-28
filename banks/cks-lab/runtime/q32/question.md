### Security Finding: SEC-132 — Deployment Retains Default Linux Capabilities

`Deployment/{{.dep}}` in namespace `{{.namespace}}` drops only `MKNOD` instead of dropping `ALL` Linux capabilities.

- **Namespace / Deployment:** `{{.namespace}}` / `{{.dep}}`
- **Staged manifest:** `/opt/course/cks-q32-drop-all.yaml`

**Acceptance criteria:**
- Container `app` drops `ALL` capabilities (`capabilities.drop[0]=ALL`).
