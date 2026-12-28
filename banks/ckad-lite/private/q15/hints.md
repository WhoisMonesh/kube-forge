Check `spec.clusterIP` on Service `{{.svc}}`.
---
`spec.clusterIP` is immutable — edit `/opt/course/ckad-q15-{{.svc}}.yaml` to `clusterIP: None`, delete the Service, and re-apply.
