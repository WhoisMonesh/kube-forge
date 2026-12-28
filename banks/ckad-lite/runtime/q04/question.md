# HTTP Liveness Probe Pod

In namespace **`{{.namespace}}`**, create Pod **`{{.pod}}`** (`nginx:1.27-alpine`) with an HTTP `livenessProbe` on path **`{{.path}}`** port `80`.
