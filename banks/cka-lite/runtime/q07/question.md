# StorageClass with WaitForFirstConsumer

Create a cluster-scoped `StorageClass` named **`{{.sc}}`**:

- `provisioner: kubernetes.io/no-provisioner`
- `volumeBindingMode: WaitForFirstConsumer`
- `reclaimPolicy: {{.reclaim}}`
