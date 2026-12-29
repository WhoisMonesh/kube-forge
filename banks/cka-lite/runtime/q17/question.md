### Incident Ticket: NET-309 — Service Has Zero Endpoints and Fails Traffic

Clients calling `Service/{{.svc}}` in namespace `{{.namespace}}` receive connection failures. `kubectl get endpoints {{.svc}} -n {{.namespace}}` returns no addresses, and backend pods listen on port `8080`.

- **Namespace:** `{{.namespace}}`
- **Service:** `{{.svc}}`

**Acceptance criteria:**
- `Service/{{.svc}}` matches the running backend Deployment pods so at least 1 ready endpoint exists.
- `Service/{{.svc}}` forwards port `80` to the backend's actual listening port (`8080`).
- No typoed selector remains on the live Service.
