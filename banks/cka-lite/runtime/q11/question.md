### Change Ticket: API-142 — Fix CRD Scope Before Multi-Tenant Rollout

The platform API team drafted `CustomResourceDefinition/{{.plural}}.{{.group}}` to let application teams manage resources independently per namespace, but the CRD was accidentally defined with cluster-wide scope.

- **CRD Name:** `{{.plural}}.{{.group}}`
- **API Group:** `{{.group}}`
- **Required `spec.scope`:** `Namespaced`
- **Staged manifest:** `/opt/course/cka-q11-crd.yaml`

**Acceptance criteria:**
- `CustomResourceDefinition/{{.plural}}.{{.group}}` exists in the cluster with `spec.scope: Namespaced`.
- Full OpenAPI v3 schema remains intact in `/opt/course/cka-q11-crd.yaml`.
