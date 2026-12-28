### Incident Ticket: INC-430 — Worker Pod Stuck in CrashLoopBackOff

`Pod/{{.pod}}` in namespace `{{.namespace}}` repeatedly fails to start container `app` immediately after creation.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Staged manifest:** `/opt/course/cka-q19-loop-pod.yaml`

**Acceptance criteria:**
- Fix the invalid container entrypoint command so the container runs cleanly using `/bin/sh`.
- `Pod/{{.pod}}` reaches `Running` phase and the broken binary path is removed from `/opt/course/cka-q19-loop-pod.yaml`.
