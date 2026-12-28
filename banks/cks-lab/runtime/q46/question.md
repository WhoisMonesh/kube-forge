# Attach imagePullSecrets

In **`{{.namespace}}`**, create ServiceAccount **`{{.sa}}`** referencing `imagePullSecrets: [{ name: {{.secret}} }]`.
