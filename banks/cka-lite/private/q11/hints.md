**Where to look:** Check `Cluster Architecture, Installation and Configuration` task **CustomResourceDefinition (CRD) Authoring**. Inspect live resource(s): `crd/{{.plural}}.{{.group}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get crd {{.plural}}.{{.group}} -o yaml`
---
**Fix strategy:** `CustomResourceDefinition/{{.plural}}.{{.group}}` was registered with `Cluster` scope instead of `Namespaced`. Recreating the CRD with `scope: Namespaced` isolates custom resources per tenant namespace.
