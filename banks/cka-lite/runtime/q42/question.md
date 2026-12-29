### Change Ticket: NET-242 — Expose Deployment Internally via ClusterIP

`Service/{{.svc}}` in namespace `{{.namespace}}` was accidentally created as `NodePort` with a broken pod selector, so internal callers see zero endpoints and the app is exposed externally.

- **Namespace:** `{{.namespace}}`
- **Service:** `{{.svc}}` (port `{{.port}}` -> `80`)
- **Backend Deployment:** `cip-app`

**Acceptance criteria:**
- `Service/{{.svc}}` uses `type: ClusterIP` and backs onto `app: cip-app` with active endpoints.
