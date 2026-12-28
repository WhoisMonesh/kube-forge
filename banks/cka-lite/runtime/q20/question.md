### Incident Ticket: NET-233 — Upstream Connection Refused on Web Service

Internal clients reach `Service/{{.svc}}` in namespace `{{.namespace}}` on port `80`, but traffic is dropped with connection refused because the Service forwards to a port the backend pods are not listening on.

- **Namespace:** `{{.namespace}}`
- **Service:** `{{.svc}}`
- **Actual backend listening port:** `8080`
- **Staged manifest:** `/opt/course/cka-q20-svc-port.yaml`

**Acceptance criteria:**
- `Service/{{.svc}}` keeps external Service port `80` and forwards to `targetPort: 8080`.
- Staged manifest retains full `Service` YAML with `9999` removed.
