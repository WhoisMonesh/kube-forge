### Incident Ticket: CAP-118 — Deployment Will Not Scale Out

Traffic rose and `Deployment/{{.app}}` in namespace `{{.namespace}}` was scaled to `{{.replicas}}`, but only some pods exist. No pod is shown as `Pending`.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.app}}`
- **Approved pod limit for the namespace:** `{{.replicas}}`

**Acceptance criteria:**
- All `{{.replicas}}` replicas are ready.
- The ResourceQuota `team-quota` stays in place, with its pod limit set to the approved value.
