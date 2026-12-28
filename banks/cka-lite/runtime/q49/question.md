# Gateway API HTTPRoute with Path Prefix

In namespace **`{{.namespace}}`**, create HTTPRoute **`{{.route}}`** attached to Gateway **`forge-gw`** (namespace `default`) matching PathPrefix **`{{.path}}`** forwarding to Service `api-svc:80`.
