Look closely at `requests.memory` vs `limits.memory` in the live cluster resource.
---
Update only the limit under `limits:` to `{{.memLim}}` and recreate the Pod with `kubectl replace --force -f`.
