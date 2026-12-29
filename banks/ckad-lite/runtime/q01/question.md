# Application Configuration Drift Incident

During a staging audit in namespace **`{{.namespace}}`**, ConfigMap **`{{.configmap}}`** (staged at **the live cluster resource**) was found carrying a stale value for key **`{{.envKey}}`**, causing the `checkout-api` Deployment to log with incorrect runtime settings.

## Acceptance Criteria
- Update ConfigMap **`{{.configmap}}`** in namespace **`{{.namespace}}`** so **`{{.envKey}}`** is set to **`{{.envVal}}`**.
- Keep the staged manifest ** the live cluster resource** intact and aligned with the live ConfigMap.
- Ensure no drifted placeholder value (`debug-legacy`) remains in the ConfigMap or staged manifest.
