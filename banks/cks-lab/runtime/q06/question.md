### Security Finding: SEC-106 — API Token Exposed Inside Non-API Pod

`Pod/{{.pod}}` in namespace `{{.namespace}}` does not talk to the Kubernetes API, yet still mounts a ServiceAccount bearer token.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Staged manifest:** `/opt/course/cks-q06-pod-token.yaml`

**Acceptance criteria:**
- `Pod/{{.pod}}` sets `spec.automountServiceAccountToken: false`.
- `automountServiceAccountToken: true` is removed from `/opt/course/cks-q06-pod-token.yaml`.
