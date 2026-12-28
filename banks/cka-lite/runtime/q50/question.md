# Gateway API HTTPRoute Attached to Gateway

In namespace **`{{.namespace}}`**, create HTTPRoute **`{{.route}}`** attached to Gateway **`forge-gw`** (namespace `default`) matching header `X-Canary: true` routing to `canary-svc:80`.
