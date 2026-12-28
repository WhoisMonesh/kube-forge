### Change Ticket: NET-244 — Convert Database Service to Headless DNS Discovery

The clustered database clients expect per-pod DNS A records from `Service/{{.svc}}` in namespace `{{.namespace}}`, but the Service was provisioned with a virtual ClusterIP instead of being headless.

- **Namespace:** `{{.namespace}}`
- **Service:** `{{.svc}}`
- **Required `spec.clusterIP`:** `None`
- **Staged manifest:** `/opt/course/cka-q44-headless.yaml`

**Acceptance criteria:**
- `Service/{{.svc}}` is headless (`spec.clusterIP: None`).
- Staged manifest retains full `Service` YAML with `clusterIP: None`.
