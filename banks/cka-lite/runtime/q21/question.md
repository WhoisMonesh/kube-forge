### Incident Ticket: CFG-121 — Deployment Running in Wrong Application Mode

`Deployment/cfg-app` in namespace `{{.namespace}}` loads its runtime environment from `ConfigMap/{{.cm}}`. Smoke tests caught that the application booted in the wrong mode instead of production.

- **Namespace:** `{{.namespace}}`
- **ConfigMap:** `{{.cm}}`
- **Deployment:** `cfg-app`
- **Required value:** `APP_MODE=prod`
- **Staged manifest:** `/opt/course/cka-q21-cfg.yaml`

**Acceptance criteria:**
- `ConfigMap/{{.cm}}` sets `APP_MODE` to `prod`.
- `Deployment/cfg-app` has `1` ready replica.
- Staged manifest no longer contains `APP_MODE: staging`.
