Look closely at `requests.memory` vs `limits.memory` in `/opt/course/ckad-q11-{{.pod}}.yaml`.
---
Update only the limit under `limits:` to `{{.memLim}}` and recreate the Pod with `kubectl replace --force -f`.
