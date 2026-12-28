# Create ClusterRole to List Nodes

In namespace **`{{.namespace}}`**, create ServiceAccount **`{{.sa}}`**. Bind it via a `ClusterRole` + `ClusterRoleBinding` allowing **`list`** on **`nodes`** (not `delete`).
