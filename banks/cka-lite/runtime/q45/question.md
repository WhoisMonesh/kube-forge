### Change Ticket: NET-245 — ExternalName Service Points to Decommissioned Host

Applications resolving `Service/{{.svc}}` in namespace `{{.namespace}}` are failing database DNS lookups because the alias still targets a retired hostname.

- **Namespace:** `{{.namespace}}`
- **Service:** `{{.svc}}`
- **Target FQDN:** `{{.target}}`
- **Staged manifest:** `/opt/course/cka-q45-ext.yaml`

**Acceptance criteria:**
- `Service/{{.svc}}` resolves via `spec.externalName: {{.target}}`.
- Old `legacy.invalid.example` reference is removed from `/opt/course/cka-q45-ext.yaml`.
