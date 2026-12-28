### Security Finding: SEC-142 — Excess `SYS_ADMIN` Capability Granted

`Pod/{{.pod}}` in namespace `{{.namespace}}` drops only `NET_RAW` and grants dangerous `SYS_ADMIN` instead of dropping `ALL` and adding only `NET_BIND_SERVICE`.

- **Namespace / Pod:** `{{.namespace}}` / `{{.pod}}`
- **Staged manifest:** `/opt/course/cks-q42-nbs.yaml`

**Acceptance criteria:**
- Drop `ALL` capabilities and add only `NET_BIND_SERVICE`.
