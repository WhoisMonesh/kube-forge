### Audit Ticket: AUD-158 — RBAC Binding Changes Not Audited

`/opt/course/kf-audrb-{{.tag}}.yaml` currently ignores `legacy.example.io/events` instead of auditing `rbac.authorization.k8s.io` `rolebindings` and `clusterrolebindings` at `RequestResponse`.

- **Policy path:** `/opt/course/kf-audrb-{{.tag}}.yaml`

**Acceptance criteria:**
- Audit API group `rbac.authorization.k8s.io` covering `rolebindings` (and `clusterrolebindings`) at `level: RequestResponse`.
