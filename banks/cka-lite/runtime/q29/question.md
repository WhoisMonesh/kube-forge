# Storage Inspection ClusterRole

In namespace **`{{.namespace}}`**, create ServiceAccount **`{{.sa}}`**. Bind it via a `ClusterRole` + `ClusterRoleBinding` allowing **`list`** on **`persistentvolumes`** (not `delete`).
