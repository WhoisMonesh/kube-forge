# Set Non-Root UID and fsGroup

In **`{{.namespace}}`**, create Pod **`{{.pod}}`** (`busybox:1.37`, `sleep 3600`) with `runAsUser: {{.uid}}` and `fsGroup: {{.uid}}`.
