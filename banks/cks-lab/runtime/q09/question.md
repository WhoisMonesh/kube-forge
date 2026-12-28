### Incident Response: IR-109 — Quarantine Policy Missing Egress Block

A suspect workload in namespace `{{.namespace}}` is supposed to be fully quarantined via `NetworkPolicy/{{.policy}}`, but only `Ingress` is blocked.

- **Namespace:** `{{.namespace}}`
- **NetworkPolicy:** `{{.policy}}`
- **Staged manifest:** `/opt/course/cks-q09-quarantine.yaml`

**Acceptance criteria:**
- `NetworkPolicy/{{.policy}}` enforces **both** `Ingress` and `Egress` default-deny.
