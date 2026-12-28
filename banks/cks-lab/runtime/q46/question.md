### Change Ticket: SUP-146 — ServiceAccount Points to Expired Registry Secret

Pods using `ServiceAccount/{{.sa}}` in namespace `{{.namespace}}` fail private image pulls because `imagePullSecrets` still references `stale-regcred` instead of `{{.secret}}`.

- **Namespace / SA:** `{{.namespace}}` / `{{.sa}}`
- **Target pull secret:** `{{.secret}}`
- **Staged manifest:** `/opt/course/cks-q46-ips.yaml`

**Acceptance criteria:**
- `ServiceAccount/{{.sa}}` references `imagePullSecrets[0].name: {{.secret}}`.
