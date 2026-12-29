### Scheduling Ticket: SCH-257 — Pod Pending Due to Misspelled NodeAffinity Key

`Pod/{{.pod}}` in namespace `{{.namespace}}` uses required `nodeAffinity`, but a typo in the label key prevents scheduling on any node.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Required affinity key:** `kubernetes.io/os` (`In: ["linux"]`)

**Acceptance criteria:**
- `Pod/{{.pod}}` matches `kubernetes.io/os` in its required `nodeAffinity` rule and reaches `Running` phase.
- Misspelled key is removed from the live cluster resource.
