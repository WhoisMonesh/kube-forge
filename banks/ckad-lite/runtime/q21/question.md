### Incident Ticket: CKAD-521 — About Half of the Order Requests Fail

Clients of `Service/{{.svc}}` in namespace `{{.namespace}}` get an answer on one request and `connection refused` on the next. It began when the team added a background worker to the same application. Every Pod is `Running` and ready, and the Service has endpoints.

- **Namespace:** `{{.namespace}}`
- **Service:** `{{.svc}}` (port `80`)
- **Workloads:** `{{.svc}}-web` serves HTTP on `8080`, `{{.svc}}-worker` serves nothing
- **Test client:** `Pod/client`

**Acceptance criteria:**
- Every request from `client` to `http://{{.svc}}` succeeds.
- Only `{{.svc}}-web` Pods receive traffic from `Service/{{.svc}}`.
- Both Deployments keep running with their current labels.
