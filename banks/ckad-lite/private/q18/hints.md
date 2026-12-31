**Where to look:** Check `Application Deployment` task **Release Deadlocked on a Single-Pod Volume**. Target namespace: `{{.namespace}}`. Start with the `Pending` Pod of `deployment/{{.deploy}}` and its events.
---
**How to inspect:** Run `kubectl describe pod` on the `Pending` Pod and read the `FailedScheduling` message, then compare `kubectl get pvc {{.deploy}}-data -n {{.namespace}} -o yaml` with the update strategy in `kubectl get deployment {{.deploy}} -n {{.namespace}} -o yaml`. Which Pod is waiting for which?
---
**Fix strategy:** The rolling update keeps the old Pod until the new one is ready, and the new one cannot be scheduled until the old one lets go of the volume. Switch the Deployment to the strategy that stops old Pods first, and clear the `rollingUpdate` settings, which that strategy does not accept.
