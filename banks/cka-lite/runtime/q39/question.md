### Operations Ticket: OPS-439 — Export Live API Resource Inventory

Before upgrading the cluster control plane, export the live API resource inventory from `kubectl api-resources` to `/opt/course/kf-{{.tag}}.txt`.

- **Output file:** `/opt/course/kf-{{.tag}}.txt`

**Acceptance criteria:**
- Overwrite `/opt/course/kf-{{.tag}}.txt` with live `kubectl api-resources` output.
- Must include `configmaps` and remove `STALE-API-INVENTORY`.
