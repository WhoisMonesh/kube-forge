### Change Ticket: NET-204 — Broken Gateway API HTTPRoute Cutover

External traffic routed through the cluster Gateway `forge-gw` is failing to reach `{{.service}}` in namespace `{{.namespace}}`. The draft HTTPRoute manifest `{{.routeName}}` was committed with stale Gateway and backend target settings during migration.

- **Namespace:** `{{.namespace}}`
- **HTTPRoute:** `{{.routeName}}`
- **Target Gateway:** `forge-gw`
- **Backend Service & Port:** `{{.service}}` on port `{{.port}}`
- **Staged manifest:** `/opt/course/cka-q02-httproute.yaml`

**Acceptance criteria:**
- `HTTPRoute/{{.routeName}}` is attached to parent Gateway `forge-gw`.
- Its first rule forwards requests to backend Service `{{.service}}` on port `{{.port}}`.
- Staged manifest retains full `HTTPRoute` structure with no legacy Gateway or dummy backend references.
