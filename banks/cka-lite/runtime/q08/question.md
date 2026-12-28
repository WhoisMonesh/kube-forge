# HorizontalPodAutoscaler Configuration

In namespace **`{{.namespace}}`**, create an HPA named **`{{.deploy}}`** targeting Deployment **`{{.deploy}}`**:

- `minReplicas: 1`
- `maxReplicas: {{.maxRep}}`
- Target CPU utilization: **`{{.cpuPct}}%`**
