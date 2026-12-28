# Create Ordered StatefulSet

In namespace **`{{.namespace}}`**, create StatefulSet **`{{.sts}}`** (`serviceName: {{.sts}}-svc`, `replicas: 2`, `busybox:1.37`, `sleep 3600`).
