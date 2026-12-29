### Incident Ticket: CFG-215 — Deployment Stuck in CreateContainerConfigError

`Deployment/api-deploy` in namespace `{{.namespace}}` cannot roll out new pods after a config cutover. Check both the Deployment's ConfigMap reference and the values inside `ConfigMap/{{.cm}}`.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `api-deploy`
- **ConfigMap:** `{{.cm}}` (must run with `APP_MODE=prod`)

**Acceptance criteria:**
- `ConfigMap/{{.cm}}` sets `APP_MODE` to `prod` (no `staging` drift left).
- `Deployment/api-deploy` references `ConfigMap/{{.cm}}` for `APP_MODE`.
- All replicas of `Deployment/api-deploy` are ready.
