### Security Finding: SEC-131 — Pod Shares Node PID and Network Namespaces

`Pod/{{.pod}}` in namespace `{{.namespace}}` can view host processes and intercept node traffic because host namespace sharing is enabled.

- **Namespace / Pod:** `{{.namespace}}` / `{{.pod}}`
- **Staged manifest:** `/opt/course/cks-q31-hostns.yaml`

**Acceptance criteria:**
- Set `hostPID: false` and `hostNetwork: false` on `Pod/{{.pod}}`.
