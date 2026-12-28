### Security Finding: SEC-135 — Deployment Permits Root Execution

`Deployment/{{.dep}}` in namespace `{{.namespace}}` explicitly disables non-root enforcement (`runAsNonRoot: false`).

- **Namespace / Deployment:** `{{.namespace}}` / `{{.dep}}`
- **Staged manifest:** `/opt/course/cks-q35-nonroot.yaml`

**Acceptance criteria:**
- Enable `runAsNonRoot: true` in the pod template `securityContext`.
