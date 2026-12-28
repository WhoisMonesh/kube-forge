Inspect `spec.securityContext` on Pod `{{.pod}}`.
---
Update both `runAsNonRoot` and `runAsUser` in `/opt/course/ckad-q14-{{.pod}}.yaml` and recreate with `kubectl replace --force -f`.
