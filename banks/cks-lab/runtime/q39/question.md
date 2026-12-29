### Security Audit: CKS-339 — Payment Pod Fails Baseline & Restricted Controls

PCI pre-flight scanning failed `Pod/{{.pod}}` in namespace `{{.namespace}}`. Apply all five mandatory container and pod hardening controls live.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`

**Acceptance criteria:**
- `runAsNonRoot: true`
- `readOnlyRootFilesystem: true`
- `allowPrivilegeEscalation: false`
- `capabilities.drop` includes `ALL`
- `seccompProfile.type: RuntimeDefault`
