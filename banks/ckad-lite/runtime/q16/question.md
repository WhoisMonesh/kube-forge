### Incident Ticket: CKAD-416 — Untrusted Workload Reaches Internal API

In namespace `{{.namespace}}`, `NetworkPolicy/{{.policy}}` is supposed to admit only pods labeled `role={{.role}}` to `Service/api` on TCP `8080`. Currently, an `untrusted` pod is allowed while the approved `web-client` is blocked.

- **Namespace:** `{{.namespace}}`
- **NetworkPolicy:** `{{.policy}}`
- **Allowed caller label:** `role={{.role}}`

**Acceptance criteria:**
- `web-client` (`role={{.role}}`) can reach `http://api:8080`.
- `rogue-client` (`role=untrusted`) is **blocked** from `http://api:8080`.
- `NetworkPolicy/{{.policy}}` enforces `Ingress` and no longer references `role=untrusted`.
