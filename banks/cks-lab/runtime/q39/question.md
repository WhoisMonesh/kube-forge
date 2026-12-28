### PCI Finding: PCI-139 — Payment Pod Fails All Three Core Hardening Controls

`Pod/{{.pod}}` in namespace `{{.namespace}}` violates our PCI baseline across root execution, writable root filesystem, and privilege escalation.

- **Namespace / Pod:** `{{.namespace}}` / `{{.pod}}`
- **Staged manifest:** `/opt/course/cks-q39-payment.yaml`

**Acceptance criteria:**
- Enable `runAsNonRoot: true`, `readOnlyRootFilesystem: true`, and `allowPrivilegeEscalation: false`.
