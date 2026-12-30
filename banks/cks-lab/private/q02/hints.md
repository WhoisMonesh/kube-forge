**Where to look:** Check `Monitoring, Logging and Runtime Security` task **Author API Server Audit Policy for Secrets**. Inspect staged file(s): `{{.auditPath}}` (also available in **File Inspector**).
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`cat {{.auditPath}}`
---
**Fix strategy:** Logging `secrets` at `RequestResponse` exposes plaintext base64-encoded credentials inside audit log pipelines. Changing that rule to `level: Metadata` retains who/what/when accountability without persisting secret payloads.
