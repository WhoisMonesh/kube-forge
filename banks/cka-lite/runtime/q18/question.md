### Postmortem Action: REL-118 — Prevent Full Downtime During Deployments

During the last release, `Deployment/{{.dep}}` in namespace `{{.namespace}}` terminated every running pod simultaneously before starting new replicas, causing brief downtime.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.dep}}`
- **Staged manifest:** `/opt/course/cka-q18-strategy.yaml`

**Acceptance criteria:**
- Switch `Deployment/{{.dep}}` to `RollingUpdate` strategy with zero unavailability (`maxUnavailable: 0`, `maxSurge: 1`).
- Remove the `Recreate` strategy from `/opt/course/cka-q18-strategy.yaml`.
