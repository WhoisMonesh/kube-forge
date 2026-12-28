### Incident Ticket: NET-219 — Service Forwarding to Wrong Port

Clients connecting to `Service/{{.svc}}` in namespace `{{.namespace}}` are receiving connection refused errors. The backend container exposes a named port (`http`), but the Service was configured with an incorrect numeric `port` and `targetPort`.

- **Namespace:** `{{.namespace}}`
- **Service:** `{{.svc}}`
- **Required Service port:** `{{.port}}`
- **Required `targetPort`:** named port `http`
- **Staged manifest:** `/opt/course/cka-q12-svc.yaml`

**Acceptance criteria:**
- `Service/{{.svc}}` listens on port `{{.port}}` and routes to named `targetPort: http`.
- Staged manifest `/opt/course/cka-q12-svc.yaml` matches live state.
