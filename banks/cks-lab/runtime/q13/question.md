### Governance Ticket: SEC-113 — Tighten Secret Quota in Sensitive Namespace

`ResourceQuota/secrets-cap` in namespace `{{.namespace}}` allows up to `100` Secrets. Tighten it to `5` to reduce secret sprawl.

- **Namespace:** `{{.namespace}}`
- **ResourceQuota:** `secrets-cap`
- **Required `secrets` limit:** `5`
- **Staged manifest:** `/opt/course/cks-q13-sec-quota.yaml`

**Acceptance criteria:**
- `ResourceQuota/secrets-cap` enforces `spec.hard.secrets=5`.
