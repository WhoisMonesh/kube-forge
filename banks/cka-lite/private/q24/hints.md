**Where to look:** Check `Troubleshooting` task **Fix Broken HTTP Liveness Probe Path**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get configmap {{.pod}}-nginx -n {{.namespace}} -o yaml`
`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='liveness={.spec.containers[0].livenessProbe.httpGet} readiness={.spec.containers[0].readinessProbe.httpGet}{"`
---
**Fix strategy:** Dual probe fault: `livenessProbe` hit `/wrong-healthz-endpoint` and `readinessProbe` targeted port `80` instead of `8080`. Updating both fields to match `ConfigMap/{{.pod}}-nginx` stabilizes the pod.
