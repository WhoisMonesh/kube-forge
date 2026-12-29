Inspect `kubectl -n {{.namespace}} describe secret {{.secret}}` to see which keys are currently defined.
---
Replace the deprecated key name in the live cluster resource with `{{.key}}` and apply.
