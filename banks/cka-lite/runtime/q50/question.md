### Change Ticket: NET-250 — Attach Canary Header Route to Production Gateway

The header-based canary route `HTTPRoute/{{.route}}` in namespace `{{.namespace}}` is still bound to `staging-gw` instead of `forge-gw`.

- **Namespace:** `{{.namespace}}`
- **HTTPRoute:** `{{.route}}`
- **Required Gateway:** `forge-gw`

**Acceptance criteria:**
- `HTTPRoute/{{.route}}` attaches to parent Gateway `forge-gw` while keeping its `x-env: canary` header match intact.
- `staging-gw` is removed from the live cluster resource.
