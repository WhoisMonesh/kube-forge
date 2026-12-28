# Drop ALL Linux Capabilities & Read-Only RootFS

In namespace **`{{.namespace}}`**, create Pod **`{{.pod}}`** with `readOnlyRootFilesystem: true`, `allowPrivilegeEscalation: false`, and `capabilities.drop: [ALL]`.
