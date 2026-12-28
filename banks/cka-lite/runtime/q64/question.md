# Static HostPath PersistentVolume

Create cluster-scoped PersistentVolume **`{{.pv}}`** with capacity **`{{.size}}`**, accessMode **`ReadWriteOnce`**, reclaimPolicy **`Retain`**, and `hostPath: { path: /var/tmp/{{.pv}} }`.
