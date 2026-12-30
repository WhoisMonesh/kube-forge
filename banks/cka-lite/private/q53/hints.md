**Where to look:** Check `Workloads and Scheduling` task **Deploy Lightweight DaemonSet**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `daemonset/{{.ds}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Run diagnostic inspection commands first to confirm the drifted state:

`kubectl get daemonset {{.ds}} -n {{.namespace}} -o jsonpath='{.spec.template.spec.containers[0].image}{"\n"}'`
---
**Fix strategy:** `DaemonSet/{{.ds}}` referenced nonexistent image tag `busybox:does-not-exist-999`. Patching the container image to `busybox:1.37` restores node agents.
