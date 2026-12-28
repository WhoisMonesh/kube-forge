# Bounded emptyDir Volume

In namespace **`{{.namespace}}`**, create Pod **`{{.pod}}`** (`busybox:1.37`, `sleep 3600`) mounting an `emptyDir` with `sizeLimit: 64Mi` at **`/cache`**.
