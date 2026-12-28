Inspect `spec.initContainers` in `/opt/course/ckad-q08-{{.pod}}.yaml`.
---
Rename `legacy-init` to `{{.initName}}` and run `kubectl replace --force -f`.
