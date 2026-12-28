# Deployment with IfNotPresent Pull Policy

In namespace **`{{.namespace}}`**, create Deployment **`{{.dep}}`** (`busybox:1.37`, `sleep 3600`) with `imagePullPolicy: IfNotPresent`.
