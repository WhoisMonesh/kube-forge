# Service with Named TargetPort

In namespace **`{{.namespace}}`**, create a `ClusterIP` Service named **`{{.svc}}`** exposing port **`{{.port}}`** with `targetPort: http` selecting `app=web`.
