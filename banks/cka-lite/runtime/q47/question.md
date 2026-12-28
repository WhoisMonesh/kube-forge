### Security Ticket: NET-247 — Outbound Traffic Unrestricted in Sandbox Namespace

`NetworkPolicy/default-deny-egress` in namespace `{{.namespace}}` was mistakenly configured with the wrong `policyTypes` direction, so pods still enjoy unrestricted outbound network access.

- **Namespace:** `{{.namespace}}`
- **NetworkPolicy:** `default-deny-egress`
- **Staged manifest:** `/opt/course/cka-q47-deny-egress.yaml`

**Acceptance criteria:**
- `NetworkPolicy/default-deny-egress` enforces `Egress` default-deny across all pods in `{{.namespace}}`.
- Stale `- Ingress` line is removed from `/opt/course/cka-q47-deny-egress.yaml`.
