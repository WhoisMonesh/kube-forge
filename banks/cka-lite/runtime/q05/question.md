### Security Finding: NET-305 — Namespace Missing Default-Deny Ingress Policy

During a zero-trust review, namespace `{{.namespace}}` was found allowing unrestricted inbound pod traffic. The existing baseline NetworkPolicy `{{.policy}}` was configured with the wrong `policyTypes` entry and leaves all pods exposed.

- **Namespace:** `{{.namespace}}`
- **NetworkPolicy:** `{{.policy}}`
- **Staged manifest:** `/opt/course/cka-q05-netpol.yaml`

**Acceptance criteria:**
- `NetworkPolicy/{{.policy}}` selects all pods (`podSelector: {}`) in `{{.namespace}}`.
- Its `policyTypes` enforces `Ingress` default-deny (no allow-all `ingress` rules).
- The staged manifest retains full `NetworkPolicy` YAML structure.
