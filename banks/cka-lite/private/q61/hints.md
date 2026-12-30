**Where to look:** Check `Workloads and Scheduling` task **Pod TopologySpreadConstraints Across Nodes**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `deployment/{{.dep}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get deployment {{.dep}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Deployment/{{.dep}}` specified invalid topology key `wrong-key`. Patching it to `kubernetes.io/hostname` restores even pod spreading across nodes.
