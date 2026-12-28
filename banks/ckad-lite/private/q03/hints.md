Inspect `kubectl -n {{.namespace}} describe secret {{.secret}}` to see which keys are currently defined.
---
Replace the deprecated key name in `/opt/course/ckad-q03-{{.secret}}.yaml` with `{{.key}}` and apply.
