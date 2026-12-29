### Security Finding: SEC-137 — Privilege Escalation Allowed on Pod

`Pod/{{.pod}}` in namespace `{{.namespace}}` allows child processes to gain extra privileges via setuid/setgid binaries.

- **Namespace / Pod:** `{{.namespace}}` / `{{.pod}}`

**Acceptance criteria:**
- Set `allowPrivilegeEscalation: false` on container `app`.
