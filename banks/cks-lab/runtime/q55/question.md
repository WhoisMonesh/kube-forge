### Audit Ticket: OPS-155 — Export Cluster Namespace Security Inventory

Export a live listing of all namespaces (with labels) to `/opt/course/kf-inv-{{.tag}}.txt` for PSA coverage verification.

- **Output file:** `/opt/course/kf-inv-{{.tag}}.txt`

**Acceptance criteria:**
- Overwrite `/opt/course/kf-inv-{{.tag}}.txt` with `kubectl get namespaces --show-labels` including `kube-system`.
