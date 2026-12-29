Check `spec.clusterIP` on Service `{{.svc}}`.
---
`spec.clusterIP` is immutable — edit the live cluster resource to `clusterIP: None`, delete the Service, and re-apply.
