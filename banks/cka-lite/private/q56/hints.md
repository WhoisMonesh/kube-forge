**Where to look:** Check `Workloads and Scheduling` task **Create Ordered StatefulSet**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `statefulset/{{.sts}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get statefulset {{.sts}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `StatefulSet/{{.sts}}` referenced `wrong-headless-svc`. Recreating it with `serviceName: {{.sts}}-svc` restores stable DNS names.
