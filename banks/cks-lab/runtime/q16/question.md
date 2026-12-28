### Security Ticket: NET-116 — Restricted Namespace Permits HTTPS Instead of DNS Only

`NetworkPolicy/dns-only-egress` in namespace `{{.namespace}}` is supposed to allow only DNS lookups, but it currently permits egress on port `443`.

- **Namespace:** `{{.namespace}}`
- **NetworkPolicy:** `dns-only-egress`
- **Required port:** `53` (UDP and TCP)
- **Staged manifest:** `/opt/course/cks-q16-dns-egress.yaml`

**Acceptance criteria:**
- `NetworkPolicy/dns-only-egress` enforces `Egress` and allows only port `53`.
