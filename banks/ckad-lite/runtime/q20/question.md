### Incident Ticket: CKAD-520 — Deployment Is There, but It Has No Pods

After a security review, the platform team tightened namespace `{{.namespace}}`. `Deployment/{{.deploy}}` was applied there today without an error, yet it shows `0/2` and `kubectl get pods` returns nothing: no failed Pod to describe and no log to read.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.deploy}}`

**Acceptance criteria:**
- `Deployment/{{.deploy}}` has `2` ready replicas.
- The namespace keeps enforcing the `restricted` Pod Security Standard. Change the workload, not the policy.
- Keep the image and the command.
