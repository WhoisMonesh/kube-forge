### Change Ticket: OBS-253 — Deploy Node-Level Log Collector DaemonSet

Observability team staged the approved DaemonSet manifest for `{{.ds}}` in namespace `{{.namespace}}`, but it has not been deployed into the cluster yet.

- **Namespace:** `{{.namespace}}`
- **DaemonSet:** `{{.ds}}`
- **Staged manifest:** `/opt/course/cka-q53-daemonset.yaml`

**Acceptance criteria:**
- `DaemonSet/{{.ds}}` exists in namespace `{{.namespace}}`.
- Staged manifest `/opt/course/cka-q53-daemonset.yaml` remains intact.
