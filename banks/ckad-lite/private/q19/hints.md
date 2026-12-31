**Where to look:** Check `Application Observability and Maintenance` task **Slow Starter Killed Before It Is Up**. Target namespace: `{{.namespace}}`. Look at who stops the container of `deployment/{{.deploy}}`: the application or the kubelet?
---
**How to inspect:** Run `kubectl describe pod` in `{{.namespace}}` and read the `Unhealthy` and `Killing` events. Then work out from `kubectl get deployment {{.deploy}} -n {{.namespace}} -o yaml` how many seconds the container gets before it is killed, and compare that with the 60 seconds it needs.
---
**Fix strategy:** Liveness checks begin at once and give up after `periodSeconds x failureThreshold`. Add a `startupProbe` on the same endpoint with a budget of 60 seconds or more. Liveness and readiness checks wait until it succeeds, so neither needs to be loosened.
