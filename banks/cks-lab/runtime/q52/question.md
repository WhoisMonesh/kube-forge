### Audit Ticket: AUD-152 — Capture Full ConfigMap Payloads in Audit Logs

Compliance requires full request and response body logging for `configmaps` mutations in `/opt/course/kf-audcm-{{.tag}}.yaml`, which currently records only `Metadata`.

- **Policy path:** `/opt/course/kf-audcm-{{.tag}}.yaml`

**Acceptance criteria:**
- Upgrade the `configmaps` rule to `level: RequestResponse`.
