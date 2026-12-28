# Read-Only RootFS + Writable /tmp

In **`{{.namespace}}`**, create Pod **`{{.pod}}`** (`busybox:1.37`, `sleep 3600`) with `readOnlyRootFilesystem: true` and an `emptyDir` mounted at `/tmp`.
