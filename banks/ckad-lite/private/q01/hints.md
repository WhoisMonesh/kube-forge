Inspect the existing keys in `{{.configmap}}` and the live cluster resource.
---
Update only the `{{.envKey}}` entry without dropping `SERVICE_NAME`, `REGION`, or `RETRY_LIMIT`, then patch/replace the live resource.
