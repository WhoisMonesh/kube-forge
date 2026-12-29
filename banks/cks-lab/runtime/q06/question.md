### Security Finding: SEC-106 — API Token Exposed Inside Non-API Pod

`Pod/{{.pod}}` in namespace `{{.namespace}}` does not talk to the Kubernetes API, yet still mounts a ServiceAccount bearer token.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`

**Acceptance criteria:**
- `Pod/{{.pod}}` sets `spec.automountServiceAccountToken: false`.
- `automountServiceAccountToken: true` is removed from the live cluster resource.
