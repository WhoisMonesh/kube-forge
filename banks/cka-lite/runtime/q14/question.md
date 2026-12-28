### Operations Ticket: OPS-401 — Refresh Cluster Pod Restart Audit Report

The existing report at `{{.outFile}}` is stale and missing live pod restart data needed for the morning SRE handoff.

- **Report path:** `{{.outFile}}`

**Acceptance criteria:**
- Overwrite `{{.outFile}}` with a live pod summary across all namespaces (`kubectl get pods -A`).
- The report must include the column header (`NAMESPACE` / `NAME` / `RESTARTS`) and must NOT contain the `STALE-REPORT` marker.
