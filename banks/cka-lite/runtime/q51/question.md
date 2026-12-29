### Incident Ticket: APP-251 — Legacy Session Drops Across Backend Replicas

Users are being logged out between requests because `Service/{{.svc}}` in namespace `{{.namespace}}` round-robins traffic instead of keeping clients pinned to the same backend pod.

- **Namespace:** `{{.namespace}}`
- **Service:** `{{.svc}}`
- **Required `sessionAffinity`:** `ClientIP`

**Acceptance criteria:**
- `Service/{{.svc}}` enables `sessionAffinity: ClientIP`.
- `sessionAffinity: None` is removed from the live cluster resource.
