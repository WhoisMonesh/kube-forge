# Expose Service via Gateway API HTTPRoute

In namespace **`{{.namespace}}`**, create an **`HTTPRoute`** named **`{{.routeName}}`** that:

1. Attaches to parent Gateway **`forge-gw`**.
2. Matches path prefix `/api`.
3. Forwards traffic to Service **`{{.service}}`** on port **`{{.port}}`**.
