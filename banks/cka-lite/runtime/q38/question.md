### Reliability Ticket: SRE-238 — Node Drains Allowed Zero Available Web Pods

During a recent node drain test, `PodDisruptionBudget/{{.pdb}}` in namespace `{{.namespace}}` permitted every `app=web` pod to be evicted simultaneously.

- **Namespace:** `{{.namespace}}`
- **PodDisruptionBudget:** `{{.pdb}}`
- **Required `minAvailable`:** `1`
- **Staged manifest:** `/opt/course/cka-q38-pdb.yaml`

**Acceptance criteria:**
- `PodDisruptionBudget/{{.pdb}}` requires `minAvailable: 1`.
- Staged manifest no longer specifies `minAvailable: 0`.
