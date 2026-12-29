### Incident Ticket: DATA-412 — Customers' Data Stopped Arriving

The `producer` workload in namespace `{{.namespace}}` can no longer push data to `Service/collector` on port 80. Two changes went out yesterday: a network hardening change and a credential rotation from `ingest-token-v1` to `ingest-token-v2` (the old token is now rejected upstream).

- **Namespace:** `{{.namespace}}`
- **Workloads:** `producer`, `collector`

**Acceptance criteria:**
- `producer` reads `INGEST_TOKEN` from the rotated Secret.
- `producer` can reach `http://collector` on port 80.
- `NetworkPolicy/default-deny-ingress` stays in place. Allow only `producer` to reach `collector`.
