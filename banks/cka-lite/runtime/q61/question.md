### Reliability Ticket: SCH-261 — Spread Deployment Replicas Across Nodes

`Deployment/{{.dep}}` in namespace `{{.namespace}}` is supposed to distribute replicas evenly across worker nodes, but its `topologySpreadConstraints` references an invalid topology label.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.dep}}`
- **Required `topologyKey`:** `kubernetes.io/hostname`
- **Staged manifest:** `/opt/course/cka-q61-tsc.yaml`

**Acceptance criteria:**
- `Deployment/{{.dep}}` uses `topologyKey: kubernetes.io/hostname`.
- Invalid `wrong-key` is removed from `/opt/course/cka-q61-tsc.yaml`.
