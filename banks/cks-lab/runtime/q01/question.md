### Audit Finding: PSA-101 — Restricted Profile Not Enforced in PCI Namespace

A security compliance scan flagged `Namespace/{{.namespace}}` because its Pod Security Admission enforcement label still allows privileged workloads.

- **Namespace:** `{{.namespace}}`
- **Required PSA profile:** `enforce: restricted`

**Acceptance criteria:**
- `Namespace/{{.namespace}}` enforces `pod-security.kubernetes.io/enforce=restricted`.
- `privileged` enforcement is removed from the live cluster resource.
