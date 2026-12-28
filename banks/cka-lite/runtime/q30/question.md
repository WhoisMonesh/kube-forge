# Read-Only Secrets ServiceAccount

In namespace **`{{.namespace}}`**, create ServiceAccount **`{{.sa}}`** permitted to **`get`** `secrets` in that namespace, but **denied** `delete` on `secrets`.
