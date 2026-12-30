**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **Register BackupSchedule Custom Resource Definition**. Inspect live resource(s): `crd/backupschedules.{{.group}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get crd backupschedules.{{.group}} -o yaml`
---
**Fix strategy:** `CustomResourceDefinition/backupschedules.{{.group}}` was registered with `Cluster` scope. Recreating it as `Namespaced` isolates backup schedules per namespace.
