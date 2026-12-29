### Security Finding: SEC-135 — Deployment Permits Root Execution

`Deployment/{{.dep}}` in namespace `{{.namespace}}` explicitly disables non-root enforcement (`runAsNonRoot: false`).

- **Namespace / Deployment:** `{{.namespace}}` / `{{.dep}}`

**Acceptance criteria:**
- Enable `runAsNonRoot: true` in the pod template `securityContext`.
