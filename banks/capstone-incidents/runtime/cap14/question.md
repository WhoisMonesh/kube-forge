# Post-Deploy Regression: SEV-1 ConfigMap Mount Shadowing & Readiness Probe Failure

After deploying `{{.app}}` in `{{.namespace}}`, existing files in `/etc/nginx/conf.d` vanished because the ConfigMap volume was missing `subPath`, and the readiness probe hits `/bad-health`.

## Staged Incident Files
- `/opt/course/capstone/cap14/deploy.yaml`
- `/opt/course/capstone/cap14/configmap.yaml`

## Acceptance Criteria
- `deploy.yaml`: set `readinessProbe.httpGet.path` to `/healthz` and `subPath` to `app.conf`.
