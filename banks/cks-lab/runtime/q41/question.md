### Secret Hygiene Ticket: SEC-141 — Plaintext Database Password in Pod Spec

`Pod/{{.pod}}` in namespace `{{.namespace}}` embeds a hardcoded plaintext password in its `env` array even though `Secret/{{.secret}}` already exists in the namespace.

- **Namespace:** `{{.namespace}}`
- **Secret / Key:** `{{.secret}}` / `DB_PASSWORD`
- **Pod:** `{{.pod}}`

**Acceptance criteria:**
- `Pod/{{.pod}}` reads `DB_PASSWORD` via `valueFrom.secretKeyRef.name: {{.secret}}`.
- Remove `HARDCODED_PLAINTEXT_SECRET` from the live cluster resource.
