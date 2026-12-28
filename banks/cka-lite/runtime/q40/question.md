### Scheduling Ticket: SCH-240 — Protect Critical Add-On Pod from Eviction

`Pod/{{.pod}}` in namespace `{{.namespace}}` runs a cluster-critical add-on but is currently assigned the wrong `priorityClassName`, putting it at risk of eviction under memory pressure.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Required priorityClassName:** `system-cluster-critical`
- **Staged manifest:** `/opt/course/cka-q40-crit-pod.yaml`

**Acceptance criteria:**
- `Pod/{{.pod}}` uses `priorityClassName: system-cluster-critical`.
- Old `default-low` setting is removed from `/opt/course/cka-q40-crit-pod.yaml`.
