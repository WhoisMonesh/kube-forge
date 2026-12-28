Inspect `spec.containers[0].readinessProbe.initialDelaySeconds` on Pod `{{.pod}}`.
---
Update `/opt/course/ckad-q05-{{.pod}}.yaml` and replace the Pod since probe delays cannot be patched on a running Pod.
