### Reliability Ticket: REL-252 — Enforce Zero Unavailability on Rollouts

`Deployment/{{.dep}}` in namespace `{{.namespace}}` currently allows half of its capacity to drop during rolling updates (`maxUnavailable: 1`). Tighten the rollout budget while keeping 2 healthy replicas running.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.dep}}`
- **Required `maxUnavailable`:** `0`
- **Staged manifest:** `/opt/course/cka-q52-rollout.yaml`

**Acceptance criteria:**
- `Deployment/{{.dep}}` has `strategy.rollingUpdate.maxUnavailable=0` and `2` ready replicas.
- Old `maxUnavailable: 1` is removed from `/opt/course/cka-q52-rollout.yaml`.
