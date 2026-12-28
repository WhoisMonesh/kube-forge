### Supply Chain Ticket: SUP-108 — Pin Mutable Image Tag to Immutable Digest

`Pod/{{.pod}}` in namespace `{{.namespace}}` deploys `nginx:latest`, which violates our immutable supply-chain policy.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Approved digest:** `nginx@sha256:6af79ae5de407283dcea8b00d5c37ace95449fd58a2b0d2112319c6b050b2994`
- **Staged manifest:** `/opt/course/cks-q08-digest.yaml`

**Acceptance criteria:**
- `Pod/{{.pod}}` pins its container image using `@sha256:`.
- Mutable `:latest` tag is removed from `/opt/course/cks-q08-digest.yaml`.
