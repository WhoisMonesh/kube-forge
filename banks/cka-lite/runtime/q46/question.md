### Incident Ticket: SEC-460 — 3-Tier Network Isolation Broken

In namespace `{{.namespace}}`, a 3-tier application runs `frontend` (`role=frontend`), `api` (`role=api`, listening on public port `8080` and admin port `9090`), and `db` (`role=db`). `NetworkPolicy/default-deny-ingress` is active, and `NetworkPolicy/allow-frontend` was misconfigured during a change window.

- **Namespace:** `{{.namespace}}`
- **Policies:** `default-deny-ingress` (keep intact), `allow-frontend`
- **Required traffic:** `role=frontend` → `role=api` on TCP **`8080` only**

**Acceptance criteria:**
- `NetworkPolicy/default-deny-ingress` remains in place.
- `frontend` pods can reach `http://api:8080`.
- `frontend` pods are **blocked** from admin port `http://api:9090`.
- `db` pods are **blocked** from calling `http://api:8080`.
