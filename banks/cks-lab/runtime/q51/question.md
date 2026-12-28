### Audit Performance Ticket: AUD-151 — Health Probe Logs Flooding Audit Storage

`/opt/course/kf-audh-{{.tag}}.yaml` logs `/healthz*` and `/readyz*` requests at `RequestResponse`, rapidly exhausting audit disk space.

- **Policy path:** `/opt/course/kf-audh-{{.tag}}.yaml`

**Acceptance criteria:**
- Suppress health check logging using `level: None` on the `/healthz*` rule.
- Retain the remaining `audit.k8s.io/v1` policy structure.
