### Incident Ticket: INC-415 — ImagePullBackOff on Frontend Pod

Monitoring alerted that `Pod/{{.pod}}` in namespace `{{.namespace}}` is stuck in `ImagePullBackOff` after an automated release referenced a nonexistent image tag.

- **Namespace:** `{{.namespace}}`
- **Pod:** `{{.pod}}`
- **Approved target image:** `{{.image}}`
- **Staged manifest:** `/opt/course/cka-q15-pod.yaml`

**Acceptance criteria:**
- `Pod/{{.pod}}` runs container image `{{.image}}`.
- The broken image tag is removed from `/opt/course/cka-q15-pod.yaml`.
