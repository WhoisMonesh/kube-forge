### Change Ticket: NET-242 — Expose Deployment Internally via ClusterIP

`Service/{{.svc}}` in namespace `{{.namespace}}` was accidentally created as `NodePort` with a broken pod selector, so internal callers see zero endpoints and the app is exposed externally.

- **Namespace:** `{{.namespace}}`
- **Service:** `{{.svc}}` (port `{{.port}}` -> `80`)
- **Backend Deployment:** `cip-app`
- **Staged manifest:** `/opt/course/cka-q42-clusterip.yaml`

**Acceptance criteria:**
- `Service/{{.svc}}` uses `type: ClusterIP` and backs onto `app: cip-app` with active endpoints.
- Staged manifest has `NodePort` and `cip-wrong` removed.
