**Where to look:** Check `Storage` task **StorageClass with WaitForFirstConsumer**. Inspect live resource(s): `storageclass/{{.sc}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get storageclass {{.sc}} -o yaml`
---
**Fix strategy:** `StorageClass/{{.sc}}` used `Immediate` binding and the wrong `reclaimPolicy`, both of which are immutable on existing StorageClasses. Recreating it live with `WaitForFirstConsumer` and `{{.reclaim}}` enforces topology-aware dynamic provisioning.
