# Least-Privilege RBAC Denying Secret Access

In namespace **`{{.namespace}}`**, create SA **`{{.sa}}`** and Role **`{{.role}}`** allowing `get` on `configmaps` only — must **NOT** access `secrets`.
