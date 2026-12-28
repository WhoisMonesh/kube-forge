# Microservice Ingress Policy Violation

A network segmentation audit in namespace **`{{.namespace}}`** flagged NetworkPolicy **`{{.policy}}`** (manifest: **`/opt/course/ckad-q16-{{.policy}}.yaml`**) because it allows traffic from pods labeled `role=untrusted` instead of the approved caller role.

## Acceptance Criteria
- Update NetworkPolicy **`{{.policy}}`** so only pods labeled **`role={{.role}}`** can reach `app=api-backend` on TCP port `8080`.
- Remove the `untrusted` selector from both the manifest and the live NetworkPolicy.
- Keep `policyTypes: ["Ingress"]` and the `app=api-backend` target selector intact.
