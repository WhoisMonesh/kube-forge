### Governance Ticket: FIN-232 — Tighten Object Count Quota in Tenant Namespace

Namespace `{{.namespace}}` currently permits `50` Services and `50` Secrets under `ResourceQuota/obj-quota`. Tighten the limits to match the approved tier.

- **Namespace:** `{{.namespace}}`
- **ResourceQuota:** `obj-quota`
- **Required caps:** `services: {{.maxSvc}}`, `secrets: 5`
- **Staged manifest:** `/opt/course/cka-q32-obj-quota.yaml`

**Acceptance criteria:**
- `ResourceQuota/obj-quota` enforces `services={{.maxSvc}}` and `secrets=5`.
- Old `"50"` caps are removed from the staged manifest.
