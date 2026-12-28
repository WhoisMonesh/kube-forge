### Change Ticket: NET-243 — Expose Lab Service via NodePort

QA engineers need external node-port access to `Service/{{.svc}}` in namespace `{{.namespace}}`, which is currently reachable only inside the cluster.

- **Namespace:** `{{.namespace}}`
- **Service:** `{{.svc}}`
- **Required Service type:** `NodePort`
- **Staged manifest:** `/opt/course/cka-q43-nodeport.yaml`

**Acceptance criteria:**
- `Service/{{.svc}}` uses `type: NodePort`.
- Staged manifest `/opt/course/cka-q43-nodeport.yaml` matches live state.
