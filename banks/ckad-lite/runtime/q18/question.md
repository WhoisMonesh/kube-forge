### Incident Ticket: CKAD-518 — Release v2 Has Been "In Progress" for an Hour

Release `v2` of `Deployment/{{.deploy}}` in namespace `{{.namespace}}` never finishes. The old `v1` Pod is still running and the new Pod stays `Pending`. Yesterday the team moved the ledger volume to an access mode that allows **one Pod at a time**, to rule out double writes.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.deploy}}`
- **Volume claim:** `{{.deploy}}-data`

**Acceptance criteria:**
- `Deployment/{{.deploy}}` finishes its rollout and runs `APP_VERSION=v2`.
- The next release must roll out without anyone deleting Pods by hand. A short stop during a release is accepted.
- `PersistentVolumeClaim/{{.deploy}}-data` keeps its access mode and stays mounted at `/data`.
