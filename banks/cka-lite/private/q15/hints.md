**Where to look:** Check `Troubleshooting` task **Troubleshooting: Fix Pod Image & Verify Spec**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `pod/{{.pod}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl describe pod {{.pod}} -n {{.namespace}}`
`kubectl get pod {{.pod}} -n {{.namespace}} -o jsonpath='image={.spec.containers[0].image} containerPort={.spec.containers[0].ports[0].containerPort} probePort={.spec.containers[0].readinessProbe.httpGet.port}{"`
---
**Fix strategy:** Masked dual fault: `Pod/{{.pod}}` referenced nonexistent tag `nginx:does-not-exist-999` (`ImagePullBackOff`), which hid a second fault where `readinessProbe.httpGet.port` polled `80` instead of `containerPort: 8080`. Updating both the image and probe port restores readiness.
