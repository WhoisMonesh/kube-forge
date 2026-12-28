### Change Ticket: STO-209 — StorageClass Causes Premature Volume Binding

Multi-zone stateful pods using StorageClass `{{.sc}}` have been getting stuck `Pending` because volumes bind before the scheduler chooses a node. Its `reclaimPolicy` also does not match the environment standard.

- **StorageClass:** `{{.sc}}`
- **Required `volumeBindingMode`:** `WaitForFirstConsumer`
- **Required `reclaimPolicy`:** `{{.reclaim}}`
- **Staged manifest:** `/opt/course/cka-q07-sc.yaml`

**Acceptance criteria:**
- `StorageClass/{{.sc}}` uses `volumeBindingMode: WaitForFirstConsumer` and `reclaimPolicy: {{.reclaim}}`.
- Staged manifest `/opt/course/cka-q07-sc.yaml` has no stale `Immediate` or `Recycle` settings.
