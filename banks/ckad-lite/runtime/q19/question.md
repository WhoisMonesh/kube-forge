### Incident Ticket: CKAD-519 — Catalog Service Never Survives Its Own Start

Since the product catalog grew, `Deployment/{{.deploy}}` in namespace `{{.namespace}}` restarts in a loop and has not served one request. Its log always ends at `warming cache`. The team confirms that the application is fine: it needs up to **60 seconds** to warm its cache before it opens port `8080`.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.deploy}}`
- **Health endpoint:** `{{.path}}` on port `8080`

**Acceptance criteria:**
- Slow starts are tolerated for at least `60` seconds, using a probe on the same health endpoint that applies **only while the container starts**.
- The `livenessProbe` stays exactly as it is, so a hang after startup is still caught within about 15 seconds.
- `Deployment/{{.deploy}}` has its Pod ready.
