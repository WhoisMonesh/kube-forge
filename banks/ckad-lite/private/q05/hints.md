Inspect `spec.containers[0].readinessProbe.initialDelaySeconds` on Pod `{{.pod}}`.
---
Update the live cluster resource and replace the Pod since probe delays cannot be patched on a running Pod.
