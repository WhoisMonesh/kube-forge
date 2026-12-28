### Security Finding: ADM-150 — ImagePolicyWebhook Fails Open

`/opt/course/kf-adm-{{.tag}}.yaml` configures `ImagePolicyWebhook` with `defaultAllow: true`, letting unverified images bypass admission when the webhook is unreachable.

- **Config path:** `/opt/course/kf-adm-{{.tag}}.yaml`

**Acceptance criteria:**
- Switch `defaultAllow` to `false` (fail-closed) while retaining the full `AdmissionConfiguration`.
