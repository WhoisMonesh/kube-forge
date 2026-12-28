### Security Finding: NET-115 — Overly Broad Egress CIDR Allows Public Internet

`NetworkPolicy/egress-internal-only` in namespace `{{.namespace}}` currently allows outbound traffic to the entire internet (`0.0.0.0/0`) instead of only internal RFC1918 networks.

- **Namespace:** `{{.namespace}}`
- **NetworkPolicy:** `egress-internal-only`
- **Required CIDR:** `10.0.0.0/8`
- **Staged manifest:** `/opt/course/cks-q15-egress-cidr.yaml`

**Acceptance criteria:**
- `NetworkPolicy/egress-internal-only` restricts egress exclusively to `10.0.0.0/8`.
