# Create and Mount ConfigMap Volume

In namespace **`{{.namespace}}`**, create ConfigMap **`{{.cm}}`** with `greeting=hello` and mount it as a volume at **`/etc/cfg`** in Pod **`{{.pod}}`** (`busybox:1.37`, `sleep 3600`).
