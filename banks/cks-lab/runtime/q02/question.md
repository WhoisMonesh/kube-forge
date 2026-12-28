### Audit Finding: AUD-102 — Secret Payloads Leaked in API Server Audit Logs

Security operations flagged the staged API server AuditPolicy at `{{.auditPath}}`. Secret access events are currently logged at a verbosity level that writes full Secret request and response bodies into audit logs.

- **Policy path:** `{{.auditPath}}`

**Acceptance criteria:**
- Log `secrets` requests strictly at `level: Metadata` (never `RequestResponse`).
- Preserve the full `audit.k8s.io/v1` `Policy` structure, `omitStages`, and non-secret rules.
