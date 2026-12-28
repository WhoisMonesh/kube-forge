### Security Finding: SEC-137 — Privilege Escalation Allowed on Pod

`Pod/{{.pod}}` in namespace `{{.namespace}}` allows child processes to gain extra privileges via setuid/setgid binaries.

- **Namespace / Pod:** `{{.namespace}}` / `{{.pod}}`
- **Staged manifest:** `/opt/course/cks-q37-pe.yaml`

**Acceptance criteria:**
- Set `allowPrivilegeEscalation: false` on container `app`.
