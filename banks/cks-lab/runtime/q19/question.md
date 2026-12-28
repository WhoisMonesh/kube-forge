# Remove cluster-admin Binding

ServiceAccount **`{{.sa}}`** in **`{{.namespace}}`** was mistakenly bound to `cluster-admin` via ClusterRoleBinding `{{.sa}}-bad`. Delete that binding so it cannot delete secrets cluster-wide.
