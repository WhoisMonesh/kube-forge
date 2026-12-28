# Fix Broken HTTP Liveness Probe Path

In namespace **`{{.namespace}}`**, Pod **`{{.pod}}`** has a failing liveness probe targeting `/does-not-exist`. Recreate it with `httpGet.path: /` on port `80`.
