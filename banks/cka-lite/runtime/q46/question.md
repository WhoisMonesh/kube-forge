# Allow-Only-Frontend Ingress Policy

In namespace **`{{.namespace}}`**, create NetworkPolicy **`allow-from-frontend`** restricting pods labeled `role=backend` to accept `Ingress` only from pods labeled `role=frontend` on TCP port `8080`.
