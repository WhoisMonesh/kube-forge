# Dynamic PersistentVolumeClaim

In namespace **`{{.namespace}}`**, create a `PersistentVolumeClaim` named **`{{.pvc}}`**:

- Access mode: `ReadWriteOnce`
- Storage request: **`{{.size}}`**
