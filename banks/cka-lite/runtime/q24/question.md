### Incident Ticket: INC-455 — Kubelet Restarting Web Pod on 404 Liveness Probe

`Pod/{{.pod}}` in namespace `{{.namespace}}` starts serving HTTP traffic on port `80`, then gets killed and restarted every few seconds because its liveness probe hits a path returning `404`.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Working HTTP path:** `/` on port `80`
- **Staged manifest:** `/opt/course/cka-q24-probe.yaml`

**Acceptance criteria:**
- `livenessProbe.httpGet.path` is updated to `/` on `Pod/{{.pod}}`.
- Stale failing probe path is removed from `/opt/course/cka-q24-probe.yaml`.
