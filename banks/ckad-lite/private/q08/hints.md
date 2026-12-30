**Where to look:** Check `Application Design and Build` task **InitContainer Boot Gate**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get pod {{.pod}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `Pod/{{.pod}}` still used the legacy initContainer `legacy-init`. Recreating the Pod with initContainer `{{.initName}}` satisfies the boot-gate contract.
