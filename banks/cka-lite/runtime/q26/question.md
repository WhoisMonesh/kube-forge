### Operations Ticket: OPS-412 — Refresh Cluster Node Health Snapshot

Before a scheduled maintenance window, export a current snapshot of all cluster nodes to `/opt/course/kf-{{.tag}}.txt`. The existing file contains only a stale placeholder.

- **Output file:** `/opt/course/kf-{{.tag}}.txt`

**Acceptance criteria:**
- Overwrite `/opt/course/kf-{{.tag}}.txt` with live `kubectl get nodes -o wide` output.
- The report shows `Ready` node status and no longer contains `STALE-NODE-INVENTORY`.
