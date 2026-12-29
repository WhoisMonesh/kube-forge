Inspect `spec.securityContext` on Pod `{{.pod}}`.
---
Update both `runAsNonRoot` and `runAsUser` in the live cluster resource and recreate with `kubectl replace --force -f`.
