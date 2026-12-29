### Security Finding: SEC-142 — Excess `SYS_ADMIN` Capability Granted

`Pod/{{.pod}}` in namespace `{{.namespace}}` drops only `NET_RAW` and grants dangerous `SYS_ADMIN` instead of dropping `ALL` and adding only `NET_BIND_SERVICE`.

- **Namespace / Pod:** `{{.namespace}}` / `{{.pod}}`

**Acceptance criteria:**
- Drop `ALL` capabilities and add only `NET_BIND_SERVICE`.
