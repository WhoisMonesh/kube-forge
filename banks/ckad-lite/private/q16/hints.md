Inspect `spec.ingress[0].from[0].podSelector.matchLabels` on NetworkPolicy `{{.policy}}`.
---
Replace `untrusted` with `{{.role}}` in `/opt/course/ckad-q16-{{.policy}}.yaml` and re-apply.
