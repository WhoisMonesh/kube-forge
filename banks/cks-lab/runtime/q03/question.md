### Security Finding: SEC-103 — Pod Running as Root with Unconfined Seccomp

`Pod/{{.pod}}` in namespace `{{.namespace}}` runs as UID `0` without syscall filtering. Harden its pod-level `securityContext`.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Required UID:** `{{.uid}}`
- **Required `seccompProfile.type`:** `RuntimeDefault`
- **Staged manifest:** `/opt/course/cks-q03-seccomp-pod.yaml`

**Acceptance criteria:**
- `Pod/{{.pod}}` runs with `runAsUser: {{.uid}}` and `seccompProfile.type: RuntimeDefault`.
- `Unconfined` and `runAsUser: 0` are removed from `/opt/course/cks-q03-seccomp-pod.yaml`.
