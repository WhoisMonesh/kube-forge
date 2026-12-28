### Security Ticket: DOS-117 — Cap Pod Count to Mitigate Fork-Bomb/DoS Risk

`ResourceQuota/sec-quota` in namespace `{{.namespace}}` allows `200` pods. Tighten the cap to `10` pods.

- **Namespace:** `{{.namespace}}`
- **ResourceQuota:** `sec-quota`
- **Required `pods` cap:** `10`
- **Staged manifest:** `/opt/course/cks-q17-dos-quota.yaml`

**Acceptance criteria:**
- `ResourceQuota/sec-quota` enforces `spec.hard.pods=10`.
