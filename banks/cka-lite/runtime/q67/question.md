### Incident Ticket: REL-301 — New Release Never Became Ready

A release of `Deployment/{{.app}}` in namespace `{{.namespace}}` is stuck: new pods never start. Customers are still served by the old pods, and the release window is closing.

- **Namespace:** `{{.namespace}}`
- **Deployment:** `{{.app}}`

**Acceptance criteria:**
- The Deployment is back on its last working revision.
- All 2 replicas are ready.
- Do not delete or recreate the Deployment.
