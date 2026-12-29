### Security Finding: RBAC-125 — Support ServiceAccount Can Exec into Pods

Tier-1 support identity `ServiceAccount/{{.sa}}` in namespace `{{.namespace}}` can currently execute arbitrary commands inside pods via `pods/exec`.

- **Namespace / SA:** `{{.namespace}}` / `{{.sa}}`

**Acceptance criteria:**
- `{{.sa}}` is **denied** `create` on `pods/exec` in `{{.namespace}}`.
