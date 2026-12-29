### Change Ticket: OPS-260 — Reduce Registry Rate-Limit Pressure

`Deployment/{{.dep}}` in namespace `{{.namespace}}` uses a pinned image tag (`nginx:1.27-alpine`) yet re-pulls from the registry on every pod restart, causing registry rate-limit warnings.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.dep}}`
- **Required `imagePullPolicy`:** `IfNotPresent`

**Acceptance criteria:**
- Container `web` in `Deployment/{{.dep}}` uses `imagePullPolicy: IfNotPresent`.
- `imagePullPolicy: Always` is removed from the live cluster resource.
