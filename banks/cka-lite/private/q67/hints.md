**Where to look:** Check `Workloads and Scheduling` task **Roll Back a Broken Release**. Target namespace: `{{.namespace}}`. Inspect live resource(s): `deployment/{{.app}}`. You can inspect live pods, services, and warning events in the **Cluster** tab.
---
**How to inspect:** Use `kubectl get deployment/{{.app}} -n {{.namespace}} -o yaml` and `kubectl describe` / `kubectl get events -n {{.namespace}} --sort-by=.lastTimestamp` to pinpoint the misconfiguration.
---
**Fix strategy:** the release pointed at an image tag that does not exist. The rolling update kept the old pods running; `rollout undo` returns the pod template to the working revision. In a GitOps setup, also revert the commit so the bad tag is not applied again.
