### Governance Ticket: FIN-115 — Enforce Pod Count Cap in Tenant Namespace

Tenant namespace `{{.namespace}}` currently has an overly generous `ResourceQuota/{{.quota}}` allowing up to `100` pods, risking noisy-neighbor saturation on shared worker nodes.

- **Namespace:** `{{.namespace}}`
- **ResourceQuota:** `{{.quota}}`
- **Required `pods` hard cap:** `{{.pods}}`
- **Staged manifest:** `/opt/course/cka-q09-quota.yaml`

**Acceptance criteria:**
- `ResourceQuota/{{.quota}}` enforces `spec.hard.pods` equal to `{{.pods}}`.
- Staged manifest retains full `ResourceQuota` YAML structure with the old `100` cap removed.
