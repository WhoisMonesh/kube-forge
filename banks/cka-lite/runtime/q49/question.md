### Change Ticket: NET-249 — HTTPRoute Path Prefix Cutover to `{{.path}}`

`HTTPRoute/{{.route}}` in namespace `{{.namespace}}` is still attached to `old-gw` and matching `/deprecated` instead of the new API prefix `{{.path}}` on `forge-gw`.

- **Namespace:** `{{.namespace}}`
- **HTTPRoute:** `{{.route}}`
- **Required Gateway:** `forge-gw`
- **Required PathPrefix:** `{{.path}}`
- **Staged manifest:** `/opt/course/cka-q49-route-prefix.yaml`

**Acceptance criteria:**
- `HTTPRoute/{{.route}}` attaches to `forge-gw` and matches `PathPrefix: {{.path}}`.
- Old `old-gw` and `/deprecated` values are removed from the manifest.
