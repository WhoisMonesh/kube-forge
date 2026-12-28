### Security Ticket: NET-114 — Metrics Scrape NetworkPolicy Opens Wrong Port

`NetworkPolicy/allow-metrics-scrape` in namespace `{{.namespace}}` restricts metrics scraping to the `monitoring` namespace, but it opens port `8080` instead of the Prometheus metrics port `9090`.

- **Namespace:** `{{.namespace}}`
- **NetworkPolicy:** `allow-metrics-scrape`
- **Required TCP port:** `9090`
- **Staged manifest:** `/opt/course/cks-q14-metrics-np.yaml`

**Acceptance criteria:**
- `NetworkPolicy/allow-metrics-scrape` enforces `Ingress` and opens port `9090` only to namespace `monitoring`.
