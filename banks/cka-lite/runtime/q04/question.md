# ClusterRole for Node Inspection

1. Create ClusterRole **`{{.crole}}`** granting `get`, `list`, and `watch` on `nodes`.
2. Create ServiceAccount **`{{.sa}}`** in namespace **`{{.namespace}}`**.
3. Bind them via a ClusterRoleBinding named **`{{.crole}}-binding`**.
