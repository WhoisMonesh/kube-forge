### Change Ticket: STO-264 — Fix Static PersistentVolume Reclaim Policy and Capacity

`PersistentVolume/{{.pv}}` is staged for critical archival data, but it was created undersized (`500Mi`) and with `reclaimPolicy: Delete` — risking permanent data loss when a PVC is released.

- **PersistentVolume:** `{{.pv}}`
- **Required capacity:** `{{.size}}`
- **Required `persistentVolumeReclaimPolicy`:** `Retain`
- **Staged manifest:** `/opt/course/cka-q64-pv.yaml`

**Acceptance criteria:**
- `PersistentVolume/{{.pv}}` has `capacity.storage={{.size}}` and `persistentVolumeReclaimPolicy=Retain`.
- Staged manifest has `500Mi` and `Delete` removed.
