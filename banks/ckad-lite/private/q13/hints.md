Run `kubectl -n {{.namespace}} get pod {{.pod}} --show-labels` to see current metadata labels.
---
Change `tier` to `{{.tier}}` via `kubectl label --overwrite` or by editing `/opt/course/ckad-q13-{{.pod}}.yaml` and applying.
