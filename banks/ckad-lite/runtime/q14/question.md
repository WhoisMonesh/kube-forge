# Admission Warning: Pod Running as Root

Security scanning flagged Pod **`{{.pod}}`** in namespace **`{{.namespace}}`** (manifest: **the live cluster resource**) because it runs as UID `0` (root) without `runAsNonRoot` enforcement.

## Acceptance Criteria
- Configure Pod **`{{.pod}}`** `spec.securityContext` with **`runAsNonRoot: true`** and **`runAsUser: {{.uid}}`**.
- Remove the insecure UID `0` setting from both the manifest and the running Pod.
