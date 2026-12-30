**Where to look:** Check `Application Observability and Maintenance` task **HTTP Liveness Probe Pod**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get configmap {{.pod}}-cfg -n {{.namespace}} -o yaml`
`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='{.spec.containers[0].livenessProbe.httpGet}{"`
---
**Fix strategy:** `Pod/{{.pod}}` probed `/wrong-health-endpoint` on port `80`, whereas `ConfigMap/{{.pod}}-cfg` serves `{{.path}}` on port `8080`. Updating both fields resolves the probe failures.
