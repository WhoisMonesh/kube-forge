### Change Ticket: NET-204 — Gateway API Cutover Returns 404

After migrating `{{.service}}` in namespace `{{.namespace}}` onto the Gateway API gateway `forge-gw`, all inbound requests fail to route. Inspect the live `HTTPRoute`, `Service`, and backend workload configuration to locate every mismatch.

- **Namespace:** `{{.namespace}}`
- **HTTPRoute:** `{{.routeName}}`
- **Target Gateway:** `forge-gw`
- **Backend Service & Port:** `{{.service}}` on port `{{.port}}`

**Acceptance criteria:**
- `HTTPRoute/{{.routeName}}` attaches to parent Gateway `forge-gw`.
- Its routing rule forwards traffic to `{{.service}}` on port `{{.port}}`.
- Neither the retired Gateway nor the placeholder backend reference remains on the live route.
