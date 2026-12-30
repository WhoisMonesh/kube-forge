**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **Create PodDisruptionBudget for Web App**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pdb/{{.pdb}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pdb {{.pdb}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `PodDisruptionBudget/{{.pdb}}` had `minAvailable: 0`, allowing total eviction during node drains. Patching `minAvailable` to `1` preserves availability during voluntary disruptions.
