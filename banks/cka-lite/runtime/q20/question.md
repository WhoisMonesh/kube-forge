# Fix Service TargetPort Mapping

In namespace **`{{.namespace}}`**, Service **`{{.svc}}`** exposes port `80` but forwards to wrong `targetPort: 9999`. Update `targetPort` to **`8080`**.
