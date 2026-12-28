### Incident Ticket: STO-265 — Pod Mounting Wrong PVC and Path

`Pod/{{.pod}}` in namespace `{{.namespace}}` is stuck waiting on a nonexistent claim and mounts data at the wrong path instead of `/data`.

- **Namespace:** `{{.namespace}}`
- **PVC:** `{{.pvc}}`
- **Pod:** `{{.pod}}` (required `mountPath: /data`)
- **Staged manifest:** `/opt/course/cka-q65-pvc-pod.yaml`

**Acceptance criteria:**
- `Pod/{{.pod}}` references `claimName: {{.pvc}}` and mounts it at `/data`.
- `wrong-pvc` and `/wrong-data` are removed from `/opt/course/cka-q65-pvc-pod.yaml`.
