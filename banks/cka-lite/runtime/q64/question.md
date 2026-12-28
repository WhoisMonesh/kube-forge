# Create PersistentVolumeClaim

In namespace **`{{.namespace}}`**, create PersistentVolumeClaim **`{{.pvc}}`** using storageClass **`local-path`**, accessMode **`ReadWriteOnce`**, requesting **`{{.size}}`**.
