### Postmortem Action: REL-118 — Prevent Full Downtime During Deployments

During the last release, `Deployment/{{.dep}}` in namespace `{{.namespace}}` terminated every running pod simultaneously before starting new replicas, causing brief downtime.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.dep}}`

**Acceptance criteria:**
- Switch `Deployment/{{.dep}}` to `RollingUpdate` strategy with zero unavailability (`maxUnavailable: 0`, `maxSurge: 1`).
- Remove the `Recreate` strategy from the live cluster resource.
