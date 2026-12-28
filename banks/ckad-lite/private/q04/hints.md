Check the `livenessProbe.httpGet.path` field in `kubectl -n {{.namespace}} describe pod {{.pod}}`.
---
Remember that Pod probe specs are immutable — edit `/opt/course/ckad-q04-{{.pod}}.yaml` and recreate with `kubectl replace --force -f`.
