# Schedule Pod via Required NodeAffinity

In namespace **`{{.namespace}}`**, create Pod **`{{.pod}}`** (`busybox:1.37`, `sleep 3600`) with required `nodeAffinity` matching `kubernetes.io/os In [linux]`.
