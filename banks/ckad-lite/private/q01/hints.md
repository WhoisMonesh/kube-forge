Inspect the existing keys in `{{.configmap}}` and `/opt/course/ckad-q01-{{.configmap}}.yaml`.
---
Update only the `{{.envKey}}` entry without dropping `SERVICE_NAME`, `REGION`, or `RETRY_LIMIT`, then re-apply the manifest.
