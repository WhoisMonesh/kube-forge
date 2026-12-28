### Security Finding: NET-118 — Admin Path Exposed via Debug Gateway Route

`HTTPRoute/{{.route}}` in namespace `{{.namespace}}` exposes `/admin` on `debug-gw`. Restrict it strictly to `/healthz` on `forge-gw`.

- **Namespace:** `{{.namespace}}`
- **HTTPRoute:** `{{.route}}`
- **Required Gateway / Path:** `forge-gw` / `/healthz`
- **Staged manifest:** `/opt/course/cks-q18-sec-route.yaml`

**Acceptance criteria:**
- `HTTPRoute/{{.route}}` attaches to `forge-gw` and matches only `/healthz`.
