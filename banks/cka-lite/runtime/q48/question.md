### Security Ticket: NET-248 — Quarantine Policy Missing Egress Isolation

Compliance requires `NetworkPolicy/deny-all` in namespace `{{.namespace}}` to block **both** inbound and outbound pod traffic, but currently only one direction is covered.

- **Namespace:** `{{.namespace}}`
- **NetworkPolicy:** `deny-all`

**Acceptance criteria:**
- `NetworkPolicy/deny-all` enforces both `Ingress` and `Egress` in `spec.policyTypes`.
- No allow rules are added; `podSelector` stays `{}`.
