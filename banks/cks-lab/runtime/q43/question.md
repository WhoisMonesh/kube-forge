### Supply Chain Ticket: SUP-143 — Allowlist Still References Untrusted Registry

The admission registry allowlist at `/opt/course/kf-imgpol-{{.tag}}.yaml` still allows pulls from `docker.io/untrusted-community` instead of `{{.registry}}`.

- **Policy path:** `/opt/course/kf-imgpol-{{.tag}}.yaml`
- **Approved registry:** `{{.registry}}`

**Acceptance criteria:**
- Replace the untrusted registry prefix with `{{.registry}}`.
