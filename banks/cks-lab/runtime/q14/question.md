### Security Audit: CKS-214 — Metrics Policy Exposes Application Port

In namespace `{{.namespace}}`, `NetworkPolicy/allow-metrics` is meant to allow Prometheus in the `monitoring` namespace to scrape metrics on TCP **`9090`** only. Currently it allows ingress on application port `8080`.

- **Namespace:** `{{.namespace}}`
- **NetworkPolicy:** `allow-metrics`

**Acceptance criteria:**
- `NetworkPolicy/allow-metrics` enforces `Ingress` from namespace label `name=monitoring`.
- Only TCP port **`9090`** is permitted (port `8080` must no longer be exposed by this policy).
