# Restrict HTTPRoute to /healthz

In namespace **`{{.namespace}}`**, create HTTPRoute **`{{.route}}`** attached to Gateway **`forge-gw`** (namespace `default`) exposing only Exact path **`/healthz`** to Service `health-svc:80`.
