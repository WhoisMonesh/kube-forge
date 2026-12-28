# Parallel Batch Job

In namespace **`{{.namespace}}`**, create Job **`{{.job}}`** (`busybox:1.37`, `echo done`, `restartPolicy: Never`) with `completions: {{.completions}}` and `parallelism: 2`.
