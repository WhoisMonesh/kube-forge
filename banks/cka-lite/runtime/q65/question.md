# Mount PVC in Pod Container

In namespace **`{{.namespace}}`**, mount existing PVC **`{{.pvc}}`** at **`/data`** inside Pod **`{{.pod}}`** (`busybox:1.37`, `sleep 3600`).
