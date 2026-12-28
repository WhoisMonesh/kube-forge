### Incident Ticket: INC-422 — Service Has Zero Ready Endpoints

Requests to `Service/{{.svc}}` in namespace `{{.namespace}}` time out immediately. The `api-app` Deployment is healthy, yet `kubectl get endpoints {{.svc}}` shows no backend pod IPs.

- **Namespace:** `{{.namespace}}`
- **Service:** `{{.svc}}`
- **Backend Deployment:** `api-app`
- **Staged manifest:** `/opt/course/cka-q17-svc-selector.yaml`

**Acceptance criteria:**
- `Service/{{.svc}}` matches the labels of `api-app` pods and exposes at least `1` ready endpoint address.
- The mismatched selector is removed from `/opt/course/cka-q17-svc-selector.yaml`.
