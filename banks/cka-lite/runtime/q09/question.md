### Governance Ticket: FIN-115 — Enforce Pod Count Cap in Tenant Namespace

Tenant namespace `{{.namespace}}` currently has an overly generous `ResourceQuota/{{.quota}}` allowing up to `100` pods, risking noisy-neighbor saturation on shared worker nodes.

- **Namespace:** `{{.namespace}}`
- **ResourceQuota:** `{{.quota}}`
- **Required `pods` hard cap:** `{{.pods}}`

**Acceptance criteria:**
- `ResourceQuota/{{.quota}}` enforces `spec.hard.pods` equal to `{{.pods}}`.
