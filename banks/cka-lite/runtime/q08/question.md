### Change Ticket: SRE-220 — HPA Ceiling Too Low for Autoscale Policy

`Deployment/{{.deploy}}` in namespace `{{.namespace}}` cannot scale out during load spikes because its `HorizontalPodAutoscaler/{{.deploy}}` is capped too low and triggers far too late.

- **Namespace:** `{{.namespace}}`
- **HPA / Target Deployment:** `{{.deploy}}`
- **Required `maxReplicas`:** `{{.maxRep}}`
- **Required CPU average utilization target:** `{{.cpuPct}}%`
- **Staged manifest:** `/opt/course/cka-q08-hpa.yaml`

**Acceptance criteria:**
- `HorizontalPodAutoscaler/{{.deploy}}` allows scaling up to `{{.maxRep}}` replicas.
- CPU target `averageUtilization` is set to `{{.cpuPct}}`.
- Staged manifest `/opt/course/cka-q08-hpa.yaml` matches live state.
