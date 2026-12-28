### Security Finding: SEC-133 — Pod Uses Root UID and Group Ownership

`Pod/{{.pod}}` in namespace `{{.namespace}}` runs as `runAsUser: 0` and `fsGroup: 0`. Set both to non-root ID `{{.uid}}`.

- **Namespace / Pod:** `{{.namespace}}` / `{{.pod}}`
- **Required ID:** `{{.uid}}`
- **Staged manifest:** `/opt/course/cks-q33-uid.yaml`

**Acceptance criteria:**
- Both `spec.securityContext.runAsUser` and `spec.securityContext.fsGroup` equal `{{.uid}}`.
