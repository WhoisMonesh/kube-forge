Inspect `spec.initContainers` in the live cluster resource.
---
Rename `legacy-init` to `{{.initName}}` and run `kubectl replace --force -f`.
