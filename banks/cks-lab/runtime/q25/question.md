# Revoke pods/exec Access

In **`{{.namespace}}`**, remove the RoleBinding **`{{.sa}}-exec-rb`** so ServiceAccount `{{.sa}}` cannot create `pods/exec`.
