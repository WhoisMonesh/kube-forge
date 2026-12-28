### Security Ticket: NET-246 — NetworkPolicy Not Protecting Backend Pods

`NetworkPolicy/allow-from-frontend` in namespace `{{.namespace}}` is meant to restrict ingress to `role=backend` pods so only `role=frontend` pods can connect, but its target `podSelector` was misconfigured.

- **Namespace:** `{{.namespace}}`
- **NetworkPolicy:** `allow-from-frontend`
- **Staged manifest:** `/opt/course/cka-q46-allow-fe.yaml`

**Acceptance criteria:**
- `NetworkPolicy/allow-from-frontend` enforces `Ingress` policy type and selects `role: backend` pods.
- Staged manifest removes `role: wrong-role`.
