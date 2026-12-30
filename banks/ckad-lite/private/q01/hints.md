**Where to look:** Check `Application Environment, Configuration and Security` task **Inject ConfigMap Key**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `configmap/{{.configmap}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get configmap {{.configmap}} -n {{.namespace}} -o yaml`
---
**Fix strategy:** `ConfigMap/{{.configmap}}` held legacy value `debug-legacy` for `{{.envKey}}`. Patching the key live to `{{.envVal}}` keeps sibling keys intact while fixing configuration.
